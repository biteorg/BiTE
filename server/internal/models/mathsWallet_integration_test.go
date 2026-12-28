//go:build integration

// Run against a throwaway Postgres only, e.g.:
//
//	GO_ENV=production BiTE_PROD_DSN="host=... dbname=..." go test -tags integration -run MathsWallet ./internal/models
package models

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
)

func newTestWallet(t *testing.T, balance int64) MathsWallet {
	t.Helper()
	w := MathsWallet{}
	saved, err := w.Save(MathsWallet{
		Slug:        "test-" + uuid.New().String()[:8],
		Title:       "Test wallet",
		Level:       1,
		Scheme:      "CAESAR",
		Network:     "LIGHTNING",
		Clue:        "KHOOR",
		AnswerHash:  "hash",
		BalanceSats: balance,
		Status:      "ACTIVE",
	})
	if err != nil || saved.ID == "" {
		t.Fatalf("save wallet: %v (id=%q)", err, saved.ID)
	}
	return saved
}

func TestMathsWalletOnlyOneCrackerWins(t *testing.T) {
	saved := newTestWallet(t, 150)
	w := MathsWallet{}

	var wg sync.WaitGroup
	var mu sync.Mutex
	winners, paid := 0, int64(0)
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			won, bal, err := w.TryMarkCracked(saved.ID, fmt.Sprintf("user-%d", i))
			if err != nil {
				t.Errorf("TryMarkCracked: %v", err)
				return
			}
			if won {
				mu.Lock()
				winners++
				paid = bal
				mu.Unlock()
			}
		}(i)
	}
	wg.Wait()

	if winners != 1 {
		t.Fatalf("want exactly 1 winner, got %d", winners)
	}
	if paid != 150 {
		t.Fatalf("winner should get the 150 sats balance, got %d", paid)
	}
	after, _ := w.FindBySlug(saved.Slug)
	if after.Status != "CRACKED" || after.BalanceSats != 0 || after.CrackedByUserID == "" || after.CrackedAt == nil {
		t.Fatalf("wallet not properly cracked: %+v", after)
	}
	// Since every player has their own copy, a wallet type that was cracked
	// under the old shared-prize game can still be paused and opened.
	if ok, _ := w.SetOpenStatus(saved.Slug, "PAUSED"); !ok {
		t.Fatal("an old cracked wallet type must be pausable")
	}

	// A new puzzle resets the crack record.
	reset, err := w.Save(MathsWallet{
		Slug: saved.Slug, Title: "Round 2", Level: 1, Scheme: "CAESAR", Network: "LIGHTNING",
		Clue: "NEW", AnswerHash: "hash2", BalanceSats: 100, Status: "ACTIVE",
	})
	if err != nil {
		t.Fatalf("reset: %v", err)
	}
	if reset.Status != "ACTIVE" || reset.CrackedByUserID != "" || reset.CrackedAt != nil || reset.BalanceSats != 100 {
		t.Fatalf("reset did not clear the crack: %+v", reset)
	}
	if ok, _ := w.SetOpenStatus(saved.Slug, "PAUSED"); !ok {
		t.Fatal("should be able to pause an active wallet")
	}
}

func TestMathsWalletAgreementsAndAttempts(t *testing.T) {
	saved := newTestWallet(t, 10)
	a := MathsWalletAgreement{}
	user := "user-" + uuid.New().String()[:8]

	for i := 0; i < 2; i++ {
		if err := a.Agree(user, saved.ID); err != nil {
			t.Fatalf("agree #%d: %v", i+1, err)
		}
	}
	set, err := a.AgreedWalletIDs(user)
	if err != nil || !set[saved.ID] || len(set) != 1 {
		t.Fatalf("agreed set wrong: %v %v", set, err)
	}

	at := MathsWalletAttempt{}
	for i := 0; i < 3; i++ {
		if err := at.Create(MathsWalletAttempt{UserID: user, MathsWalletID: saved.ID}); err != nil {
			t.Fatalf("attempt: %v", err)
		}
	}
	n, err := at.CountSince(user, saved.ID, time.Now().Add(-time.Hour))
	if err != nil || n != 3 {
		t.Fatalf("want 3 attempts, got %d (%v)", n, err)
	}
}

func TestMathsWalletPayoutStateMachine(t *testing.T) {
	saved := newTestWallet(t, 100)
	p := MathsWalletPayout{}

	created, err := p.Create(MathsWalletPayout{MathsWalletID: saved.ID, UserID: "u1", AmountSats: 100, Status: "PENDING"})
	if err != nil || created.ID == "" {
		t.Fatalf("create payout: %v", err)
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	sends := 0
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ok, err := p.MarkSending(created.ID)
			if err != nil {
				t.Errorf("MarkSending: %v", err)
			}
			if ok {
				mu.Lock()
				sends++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if sends != 1 {
		t.Fatalf("payout must move to SENDING exactly once, got %d", sends)
	}

	if ok, _ := p.ClaimForRetry(created.ID); ok {
		t.Fatal("a SENDING payout must not be retryable")
	}
	if err := p.SetStatus(created.ID, "FAILED", "boom", "a@blink.sv", nil); err != nil {
		t.Fatalf("SetStatus: %v", err)
	}
	if ok, _ := p.ClaimForRetry(created.ID); !ok {
		t.Fatal("a FAILED payout should be retryable")
	}
	got, _ := p.FindOne(created.ID)
	if got.Status != "PENDING" || got.Address != "a@blink.sv" || got.Info != "boom" {
		t.Fatalf("unexpected payout after retry: %+v", got)
	}

	time.Sleep(10 * time.Millisecond)
	newer, _ := p.Create(MathsWalletPayout{MathsWalletID: saved.ID, UserID: "u2", AmountSats: 50, Status: "HELD"})
	latest, err := p.LatestForWallet(saved.ID)
	if err != nil || latest.ID != newer.ID {
		t.Fatalf("LatestForWallet should return the newest payout: %v %+v", err, latest)
	}
}
