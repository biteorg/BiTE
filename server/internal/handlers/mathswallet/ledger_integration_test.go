//go:build integration

// Run against a throwaway Postgres only (see internal/models tests).
package mathswallet

import (
	"encoding/json"
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Tibz-Dankan/BiTE/internal/models"
	"github.com/Tibz-Dankan/BiTE/internal/pkg"
	"github.com/Tibz-Dankan/BiTE/internal/types"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type fakeLedgerBlink struct {
	invoiceStatus string
	payStatus     string
	payErr        error
	balance       int64
	pays          int
}

func (f *fakeLedgerBlink) CreateInvoiceOnBehalfOfRecipient(_ string, amount int64, _ string, _ int) (*pkg.LnInvoice, error) {
	return &pkg.LnInvoice{PaymentRequest: "lnbc-" + uuid.New().String(), PaymentHash: "hash", Satoshis: amount}, nil
}
func (f *fakeLedgerBlink) GetInvoicePaymentStatus(string) (string, error) {
	return f.invoiceStatus, nil
}
func (f *fakeLedgerBlink) CheckLightningAddressAvailability(a string) (*types.LightningAddressInfo, error) {
	if strings.HasPrefix(a, "bitcoinhighschool@") {
		return &types.LightningAddressInfo{WalletID: "bite-wallet", WalletCurrency: "BTC"}, nil
	}
	if strings.HasPrefix(a, "nobody@") {
		return &types.LightningAddressInfo{}, nil
	}
	return &types.LightningAddressInfo{WalletID: "user-wallet", WalletCurrency: "BTC"}, nil
}
func (f *fakeLedgerBlink) PayLightningAddress(_, _ string, _ int64, _ string) (*pkg.BlinkPayResult, error) {
	f.pays++
	if f.payErr != nil {
		return nil, f.payErr
	}
	return &pkg.BlinkPayResult{Status: f.payStatus, ErrorMessage: "no route", Transaction: &types.TransactionDetail{ID: "tx9"}}, nil
}
func (f *fakeLedgerBlink) GetWalletBalance(string) (int64, error) { return f.balance, nil }

func ledgerApp(t *testing.T, userID string, fake *fakeLedgerBlink) *fiber.App {
	t.Helper()
	t.Setenv("MATHS_WALLETS_LEDGER", "on")
	t.Setenv("BLINK_WALLET_ID", "bite-wallet")
	t.Setenv("MATHS_WALLET_LEDGER_CAP_SATS", "1000")
	old := newLedgerBlink
	newLedgerBlink = func() ledgerBlink { return fake }
	t.Cleanup(func() { newLedgerBlink = old })
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error { c.Locals("userID", userID); return c.Next() })
	app.Get("/ledger/:kind", GetLedgerAccount)
	app.Post("/ledger/:kind/receive", CreateLedgerInvoice)
	app.Get("/ledger/:kind/invoices/:id", GetLedgerInvoice)
	app.Post("/ledger/:kind/send", SendLedgerToBlink)
	app.Post("/ledger/:kind/transfer", TransferLedger)
	return app
}

func call(t *testing.T, app *fiber.App, method, path, body string) (int, map[string]interface{}) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(resp.Body)
	out := map[string]interface{}{}
	_ = json.Unmarshal(raw, &out)
	return resp.StatusCode, out
}

func fund(t *testing.T, app *fiber.App, fake *fakeLedgerBlink, sats string) {
	t.Helper()
	code, out := call(t, app, "POST", "/ledger/hub/receive", `{"amountSats":`+sats+`}`)
	if code != 201 {
		t.Fatalf("receive: %d %v", code, out)
	}
	id := out["data"].(map[string]interface{})["id"].(string)
	fake.invoiceStatus = "PAID"
	for i := 0; i < 3; i++ { // polling twice must not credit twice
		if code, out := call(t, app, "GET", "/ledger/hub/invoices/"+id, ""); code != 200 {
			t.Fatalf("invoice: %d %v", code, out)
		}
	}
}

func myBalance(t *testing.T, userID string) int64 {
	acc, err := models.GetOrCreateLedgerAccount(userID, "HUB")
	if err != nil {
		t.Fatal(err)
	}
	return acc.BalanceSats
}

func TestLedgerOffByDefault(t *testing.T) {
	t.Setenv("MATHS_WALLETS_LEDGER", "")
	app := fiber.New()
	app.Get("/ledger/:kind", GetLedgerAccount)
	if code, _ := call(t, app, "GET", "/ledger/hub", ""); code != 404 {
		t.Fatalf("want 404 while switched off, got %d", code)
	}
}

func TestLedgerReceiveAndSend(t *testing.T) {
	user := "u-" + uuid.New().String()[:8]
	fake := &fakeLedgerBlink{invoiceStatus: "PENDING", payStatus: "SUCCESS", balance: 1_000_000}
	app := ledgerApp(t, user, fake)

	if code, _ := call(t, app, "GET", "/ledger/seed", ""); code != 404 {
		t.Fatalf("unknown kind should be 404, got %d", code)
	}
	if code, _ := call(t, app, "POST", "/ledger/hub/receive", `{"amountSats":1001}`); code != 400 {
		t.Fatalf("over-cap invoice should be refused, got %d", code)
	}
	fund(t, app, fake, "400")
	if b := myBalance(t, user); b != 400 {
		t.Fatalf("want 400 after deposit, got %d", b)
	}
	if code, _ := call(t, app, "POST", "/ledger/hub/receive", `{"amountSats":700}`); code != 400 {
		t.Fatalf("deposit past the cap should be refused, got %d", code)
	}

	for _, c := range []struct{ body, why string }{
		{`{"address":"me@walletofsatoshi.com","amountSats":10}`, "non-Blink address"},
		{`{"address":"bitcoinhighschool@blink.sv","amountSats":10}`, "BHS's own wallet"},
		{`{"address":"nobody@blink.sv","amountSats":10}`, "unknown Blink user"},
		{`{"address":"me@blink.sv","amountSats":401}`, "more than the balance"},
	} {
		if code, _ := call(t, app, "POST", "/ledger/hub/send", c.body); code != 400 {
			t.Fatalf("%s should be refused, got %d", c.why, code)
		}
	}
	if fake.pays != 0 {
		t.Fatalf("refused sends must not reach Blink")
	}

	if code, out := call(t, app, "POST", "/ledger/hub/send", `{"address":"me@blink.sv","amountSats":100}`); code != 200 {
		t.Fatalf("send: %d %v", code, out)
	}
	if b := myBalance(t, user); b != 300 {
		t.Fatalf("want 300 after sending 100, got %d", b)
	}

	fake.payStatus = "FAILURE"
	if code, _ := call(t, app, "POST", "/ledger/hub/send", `{"address":"me@blink.sv","amountSats":50}`); code != 502 {
		t.Fatalf("failed send should be 502, got %d", code)
	}
	if b := myBalance(t, user); b != 300 {
		t.Fatalf("failed send must return the sats, balance %d", b)
	}

	fake.payErr = errors.New("timeout")
	if code, _ := call(t, app, "POST", "/ledger/hub/send", `{"address":"me@blink.sv","amountSats":50}`); code != 202 {
		t.Fatalf("unknown outcome should be 202 pending, got %d", code)
	}
	if b := myBalance(t, user); b != 250 {
		t.Fatalf("unknown outcome keeps the sats out until checked, balance %d", b)
	}
}

func TestLedgerSendsPauseWhenBlinkIsShort(t *testing.T) {
	user := "u-" + uuid.New().String()[:8]
	fake := &fakeLedgerBlink{invoiceStatus: "PENDING", payStatus: "SUCCESS", balance: 1_000_000}
	app := ledgerApp(t, user, fake)
	fund(t, app, fake, "200")

	totals, _ := models.GetLedgerTotals()
	fake.balance = totals.MustCoverSats() - 1
	if code, _ := call(t, app, "POST", "/ledger/hub/send", `{"address":"me@blink.sv","amountSats":10}`); code != 503 {
		t.Fatalf("sends must pause when Blink holds less than users are owed, got %d", code)
	}
	if fake.pays != 0 || myBalance(t, user) != 200 {
		t.Fatalf("paused send touched money: pays=%d balance=%d", fake.pays, myBalance(t, user))
	}
}

func TestLedgerTransferBetweenUsers(t *testing.T) {
	alice, bob := "u-"+uuid.New().String()[:8], "u-"+uuid.New().String()[:8]
	fake := &fakeLedgerBlink{invoiceStatus: "PENDING", payStatus: "SUCCESS", balance: 1_000_000}
	appA := ledgerApp(t, alice, fake)
	fund(t, appA, fake, "300")
	bobAcc, _ := models.GetOrCreateLedgerAccount(bob, "HUB")

	if code, _ := call(t, appA, "POST", "/ledger/hub/transfer", `{"toAccountID":"`+bobAcc.ID+`","amountSats":120}`); code != 200 {
		t.Fatalf("transfer failed: %d", code)
	}
	if myBalance(t, alice) != 180 || myBalance(t, bob) != 120 {
		t.Fatalf("want 180/120, got %d/%d", myBalance(t, alice), myBalance(t, bob))
	}
	if code, _ := call(t, appA, "POST", "/ledger/hub/transfer", `{"toAccountID":"not-a-uuid","amountSats":1}`); code != 400 {
		t.Fatalf("bad recipient should be 400, got %d", code)
	}
	if fake.pays != 0 {
		t.Fatalf("transfers inside BHS must not call Blink")
	}
}
