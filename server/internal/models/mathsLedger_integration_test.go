//go:build integration

// Run against a throwaway Postgres only, e.g.:
//
//	GO_ENV=production BiTE_PROD_DSN="host=... dbname=..." go test -tags integration -run Ledger ./internal/models
package models

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
)

func newLedgerAccount(t *testing.T, balance int64) MathsLedgerAccount {
	t.Helper()
	acc, err := GetOrCreateLedgerAccount("user-"+uuid.New().String()[:8], "HUB")
	if err != nil || acc.ID == "" {
		t.Fatalf("create account: %v", err)
	}
	if balance > 0 {
		inv, err := CreateLedgerInvoice(MathsLedgerInvoice{AccountID: acc.ID, AmountSats: balance,
			PaymentRequest: "lnbc-" + uuid.New().String(), PaymentHash: "h", ExpiresAt: time.Now().Add(time.Hour)})
		if err != nil {
			t.Fatal(err)
		}
		if ok, err := CreditPaidInvoice(inv.ID); err != nil || !ok {
			t.Fatalf("credit: %v %v", ok, err)
		}
	}
	acc, _ = FindLedgerAccount(acc.ID)
	return acc
}

func balanceOf(t *testing.T, id string) int64 {
	t.Helper()
	acc, err := FindLedgerAccount(id)
	if err != nil {
		t.Fatal(err)
	}
	return acc.BalanceSats
}

func TestLedgerAccountIsCreatedOnce(t *testing.T) {
	user := "user-" + uuid.New().String()[:8]
	var wg sync.WaitGroup
	ids := make(chan string, 10)
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			acc, err := GetOrCreateLedgerAccount(user, "HUB")
			if err != nil {
				t.Error(err)
				return
			}
			ids <- acc.ID
		}()
	}
	wg.Wait()
	close(ids)
	first := ""
	for id := range ids {
		if first == "" {
			first = id
		} else if id != first {
			t.Fatalf("two accounts for one user: %s %s", first, id)
		}
	}
}

func TestLedgerInvoiceIsCreditedOnlyOnce(t *testing.T) {
	acc := newLedgerAccount(t, 0)
	inv, err := CreateLedgerInvoice(MathsLedgerInvoice{AccountID: acc.ID, AmountSats: 250,
		PaymentRequest: "lnbc-" + uuid.New().String(), PaymentHash: "hash-250", ExpiresAt: time.Now().Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	credits := 0
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ok, err := CreditPaidInvoice(inv.ID)
			if err != nil {
				t.Error(err)
			}
			if ok {
				mu.Lock()
				credits++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if credits != 1 || balanceOf(t, acc.ID) != 250 {
		t.Fatalf("want 1 credit and 250 sats, got %d credits and %d sats", credits, balanceOf(t, acc.ID))
	}
	// A paid invoice can't later be marked expired.
	_ = MarkLedgerInvoiceExpired(inv.ID)
	got, _ := FindLedgerInvoice(acc.ID, inv.ID)
	if got.Status != LedgerInvoicePaid {
		t.Fatalf("paid invoice became %s", got.Status)
	}
}

func TestLedgerSendsNeverOverspend(t *testing.T) {
	acc := newLedgerAccount(t, 100)
	var wg sync.WaitGroup
	var mu sync.Mutex
	ok, refused := 0, 0
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := BeginLedgerSend(acc.ID, 30, "a@blink.sv")
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				ok++
			case errors.Is(err, ErrLedgerInsufficient):
				refused++
			default:
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if ok != 3 || refused != 7 || balanceOf(t, acc.ID) != 10 {
		t.Fatalf("want 3 sends, 7 refused, 10 left; got %d, %d, %d", ok, refused, balanceOf(t, acc.ID))
	}
}

func TestLedgerFailedSendIsRefundedOnce(t *testing.T) {
	acc := newLedgerAccount(t, 100)
	entry, err := BeginLedgerSend(acc.ID, 60, "a@blink.sv")
	if err != nil {
		t.Fatal(err)
	}
	if balanceOf(t, acc.ID) != 40 {
		t.Fatalf("send should take the sats first")
	}
	for i := 0; i < 3; i++ {
		if err := FailLedgerSend(entry.ID, "Blink said no"); err != nil {
			t.Fatal(err)
		}
	}
	if balanceOf(t, acc.ID) != 100 {
		t.Fatalf("want 100 back after a failed send, got %d", balanceOf(t, acc.ID))
	}
	// A settled send can't be refunded.
	e2, _ := BeginLedgerSend(acc.ID, 50, "a@blink.sv")
	if err := SettleLedgerSend(e2.ID, "tx1"); err != nil {
		t.Fatal(err)
	}
	_ = FailLedgerSend(e2.ID, "late failure")
	if balanceOf(t, acc.ID) != 50 {
		t.Fatalf("settled send was refunded: balance %d", balanceOf(t, acc.ID))
	}
}

func TestLedgerTransfers(t *testing.T) {
	a := newLedgerAccount(t, 500)
	b := newLedgerAccount(t, 100)
	if err := TransferLedger(a.ID, a.ID, 10, 0); !errors.Is(err, ErrLedgerSameAccount) {
		t.Fatalf("self transfer: %v", err)
	}
	if err := TransferLedger(a.ID, b.ID, 501, 0); !errors.Is(err, ErrLedgerInsufficient) {
		t.Fatalf("overspend transfer: %v", err)
	}
	if err := TransferLedger(a.ID, b.ID, 450, 500); !errors.Is(err, ErrLedgerOverCap) {
		t.Fatalf("cap: %v", err)
	}
	// Opposite transfers at the same time must not deadlock or lose sats.
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(2)
		go func() { defer wg.Done(); _ = TransferLedger(a.ID, b.ID, 5, 0) }()
		go func() { defer wg.Done(); _ = TransferLedger(b.ID, a.ID, 5, 0) }()
	}
	wg.Wait()
	if balanceOf(t, a.ID)+balanceOf(t, b.ID) != 600 {
		t.Fatalf("sats lost or made: %d + %d", balanceOf(t, a.ID), balanceOf(t, b.ID))
	}
	entries, _ := RecentLedgerEntries(a.ID, 100)
	var sum int64
	for _, e := range entries {
		if e.Status == LedgerEntrySettled {
			sum += e.AmountSats
		}
	}
	if sum != balanceOf(t, a.ID) {
		t.Fatalf("entries (%d) don't add up to the balance (%d)", sum, balanceOf(t, a.ID))
	}
}

func TestLedgerTotalsCountPendingSends(t *testing.T) {
	before, err := GetLedgerTotals()
	if err != nil {
		t.Fatal(err)
	}
	acc := newLedgerAccount(t, 300)
	if _, err := BeginLedgerSend(acc.ID, 120, "a@blink.sv"); err != nil {
		t.Fatal(err)
	}
	after, _ := GetLedgerTotals()
	if after.BalanceSats-before.BalanceSats != 180 || after.PendingSendSats-before.PendingSendSats != 120 ||
		after.MustCoverSats()-before.MustCoverSats() != 300 {
		t.Fatalf("totals wrong: before %+v after %+v", before, after)
	}
}
