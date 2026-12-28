//go:build integration

// Run against a throwaway Postgres only (see internal/models tests).
package mathswallet

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Tibz-Dankan/BiTE/internal/pkg/hubsig"
	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcd/btcec/v2/schnorr"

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
	app.Post("/ledger/:kind/devices", RegisterLedgerDevice)
	app.Delete("/ledger/:kind/devices/:id", RevokeLedgerDevice)
	return app
}

func call(t *testing.T, app *fiber.App, method, path, body string, headers ...string) (int, map[string]interface{}) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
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

// phone is a device key, like the one the Hub wallet makes on a phone.
type phone struct {
	priv *btcec.PrivateKey
	pub  string
}

func newPhone(t *testing.T) phone {
	t.Helper()
	priv, err := btcec.NewPrivateKey()
	if err != nil {
		t.Fatal(err)
	}
	return phone{priv: priv, pub: hex.EncodeToString(schnorr.SerializePubKey(priv.PubKey()))}
}

func (p phone) headers(t *testing.T, action, accountID, body string, at time.Time) []string {
	t.Helper()
	msg := hubsig.Message(action, accountID, at.Unix(), []byte(body))
	sig, err := schnorr.Sign(p.priv, msg[:])
	if err != nil {
		t.Fatal(err)
	}
	return []string{"X-MW-Key", p.pub, "X-MW-Time", strconv.FormatInt(at.Unix(), 10), "X-MW-Sig", hex.EncodeToString(sig.Serialize())}
}

func link(t *testing.T, app *fiber.App, p phone) {
	t.Helper()
	if code, out := call(t, app, "POST", "/ledger/hub/devices", `{"publicKey":"`+p.pub+`","label":"test phone"}`); code != 201 {
		t.Fatalf("link phone: %d %v", code, out)
	}
}

// signed calls a send/transfer route with a fresh signature from p.
func signed(t *testing.T, app *fiber.App, p phone, user, action, body string) (int, map[string]interface{}) {
	t.Helper()
	acc, _ := models.GetOrCreateLedgerAccount(user, "HUB")
	return call(t, app, "POST", "/ledger/hub/"+action, body, p.headers(t, action, acc.ID, body, time.Now())...)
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

	if code, _ := call(t, app, "GET", "/ledger/lattice", ""); code != 404 {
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

	p := newPhone(t)
	link(t, app, p)
	for _, c := range []struct{ body, why string }{
		{`{"address":"me@walletofsatoshi.com","amountSats":10}`, "non-Blink address"},
		{`{"address":"bitcoinhighschool@blink.sv","amountSats":10}`, "BHS's own wallet"},
		{`{"address":"nobody@blink.sv","amountSats":10}`, "unknown Blink user"},
		{`{"address":"me@blink.sv","amountSats":401}`, "more than the balance"},
	} {
		if code, _ := signed(t, app, p, user, "send", c.body); code != 400 {
			t.Fatalf("%s should be refused, got %d", c.why, code)
		}
	}
	if fake.pays != 0 {
		t.Fatalf("refused sends must not reach Blink")
	}

	if code, out := signed(t, app, p, user, "send", `{"address":"me@blink.sv","amountSats":100}`); code != 200 {
		t.Fatalf("send: %d %v", code, out)
	}
	if b := myBalance(t, user); b != 300 {
		t.Fatalf("want 300 after sending 100, got %d", b)
	}

	fake.payStatus = "FAILURE"
	if code, _ := signed(t, app, p, user, "send", `{"address":"me@blink.sv","amountSats":50}`); code != 502 {
		t.Fatalf("failed send should be 502, got %d", code)
	}
	if b := myBalance(t, user); b != 300 {
		t.Fatalf("failed send must return the sats, balance %d", b)
	}

	fake.payErr = errors.New("timeout")
	// (A different body: the same body signed in the same second is a replay.)
	if code, _ := signed(t, app, p, user, "send", `{"address":"me@blink.sv","amountSats":50,"note":"retry"}`); code != 202 {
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
	p := newPhone(t)
	link(t, app, p)
	if code, _ := signed(t, app, p, user, "send", `{"address":"me@blink.sv","amountSats":10}`); code != 503 {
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

	p := newPhone(t)
	link(t, appA, p)
	if code, _ := signed(t, appA, p, alice, "transfer", `{"toAccountID":"`+bobAcc.ID+`","amountSats":120}`); code != 200 {
		t.Fatalf("transfer failed: %d", code)
	}
	if myBalance(t, alice) != 180 || myBalance(t, bob) != 120 {
		t.Fatalf("want 180/120, got %d/%d", myBalance(t, alice), myBalance(t, bob))
	}
	if code, _ := signed(t, appA, p, alice, "transfer", `{"toAccountID":"not-a-uuid","amountSats":1}`); code != 400 {
		t.Fatalf("bad recipient should be 400, got %d", code)
	}
	if fake.pays != 0 {
		t.Fatalf("transfers inside BHS must not call Blink")
	}
}

func TestHubSendsNeedTheLinkedPhone(t *testing.T) {
	user := "u-" + uuid.New().String()[:8]
	fake := &fakeLedgerBlink{invoiceStatus: "PENDING", payStatus: "SUCCESS", balance: 1_000_000}
	app := ledgerApp(t, user, fake)
	fund(t, app, fake, "500")
	acc, _ := models.GetOrCreateLedgerAccount(user, "HUB")
	body := `{"address":"me@blink.sv","amountSats":10}`

	if code, _ := call(t, app, "POST", "/ledger/hub/send", body); code != 401 {
		t.Fatalf("unsigned send must be refused, got %d", code)
	}
	p := newPhone(t)
	if code, _ := signed(t, app, p, user, "send", body); code != 401 {
		t.Fatalf("a phone that isn't linked must be refused, got %d", code)
	}
	link(t, app, p)
	link(t, app, p) // linking the same key again is harmless

	h := p.headers(t, "send", acc.ID, body, time.Now())
	if code, _ := call(t, app, "POST", "/ledger/hub/send", `{"address":"me@blink.sv","amountSats":400}`, h...); code != 401 {
		t.Fatalf("a signature for 10 sats must not approve 400, got %d", code)
	}
	if code, _ := call(t, app, "POST", "/ledger/hub/send", body, p.headers(t, "send", acc.ID, body, time.Now().Add(-10*time.Minute))...); code != 401 {
		t.Fatalf("an old signature must be refused, got %d", code)
	}
	fresh := p.headers(t, "send", acc.ID, body, time.Now())
	if code, _ := call(t, app, "POST", "/ledger/hub/send", body, fresh...); code != 200 {
		t.Fatalf("good signed send failed: %d", code)
	}
	if code, _ := call(t, app, "POST", "/ledger/hub/send", body, fresh...); code != 401 {
		t.Fatalf("a replayed signature must be refused, got %d", code)
	}
	if fake.pays != 1 || myBalance(t, user) != 490 {
		t.Fatalf("want exactly one payment of 10, got %d payments, balance %d", fake.pays, myBalance(t, user))
	}

	// A second phone waits before it can send; a removed phone can't send.
	p2 := newPhone(t)
	link(t, app, p2)
	if code, out := signed(t, app, p2, user, "send", body); code != 403 {
		t.Fatalf("new second phone must wait, got %d %v", code, out)
	}
	_, view := call(t, app, "GET", "/ledger/hub", "")
	devices := view["data"].(map[string]interface{})["devices"].([]interface{})
	if len(devices) != 2 {
		t.Fatalf("want 2 linked phones, got %d", len(devices))
	}
	firstID := devices[0].(map[string]interface{})["id"].(string)
	if code, _ := call(t, app, "DELETE", "/ledger/hub/devices/"+firstID, ""); code != 200 {
		t.Fatalf("remove phone: %d", code)
	}
	if code, _ := signed(t, app, p, user, "send", body); code != 401 {
		t.Fatalf("a removed phone must be refused, got %d", code)
	}
	// Someone else's wallet can't link a key that's already taken.
	other := ledgerApp(t, "u-"+uuid.New().String()[:8], fake)
	if code, _ := call(t, other, "POST", "/ledger/hub/devices", `{"publicKey":"`+p2.pub+`"}`); code != 400 {
		t.Fatalf("taking another wallet's key must be refused, got %d", code)
	}
}

// seedCall signs a seed-wallet request: the key is the wallet, so the
// message's account part is the public key.
func seedCall(t *testing.T, app *fiber.App, p phone, method, path, action, body string, at time.Time) (int, map[string]interface{}) {
	t.Helper()
	return call(t, app, method, path, body, p.headers(t, action, p.pub, body, at)...)
}

func TestSeedWalletBelongsToTheWords(t *testing.T) {
	fake := &fakeLedgerBlink{invoiceStatus: "PENDING", payStatus: "SUCCESS", balance: 1_000_000}
	alice, bob := "u-"+uuid.New().String()[:8], "u-"+uuid.New().String()[:8]
	appA := ledgerApp(t, alice, fake)
	appB := ledgerApp(t, bob, fake)
	words := newPhone(t) // the key the 12 words make
	now := time.Now()

	if code, _ := call(t, appA, "GET", "/ledger/seed", ""); code != 401 {
		t.Fatalf("a seed wallet must not open without its key, got %d", code)
	}
	code, out := seedCall(t, appA, words, "GET", "/ledger/seed", "view", "", now)
	if code != 200 {
		t.Fatalf("open seed wallet: %d %v", code, out)
	}
	accID := out["data"].(map[string]interface{})["account"].(map[string]interface{})["id"].(string)

	// Deposit 300 as Alice.
	body := `{"amountSats":300}`
	code, out = seedCall(t, appA, words, "POST", "/ledger/seed/receive", "receive", body, now)
	if code != 201 {
		t.Fatalf("seed receive: %d %v", code, out)
	}
	invID := out["data"].(map[string]interface{})["id"].(string)
	fake.invoiceStatus = "PAID"
	for i := 0; i < 2; i++ { // reads can repeat with the same signature
		if code, _ := seedCall(t, appA, words, "GET", "/ledger/seed/invoices/"+invID, "invoice", "", now); code != 200 {
			t.Fatalf("invoice poll %d: %d", i, code)
		}
	}

	// Bob, signed in as himself, types the same words: same wallet, same sats.
	code, out = seedCall(t, appB, words, "GET", "/ledger/seed", "view", "", now)
	acc := out["data"].(map[string]interface{})["account"].(map[string]interface{})
	if code != 200 || acc["id"] != accID || acc["balanceSats"].(float64) != 300 {
		t.Fatalf("Bob should open Alice's seed wallet with the words: %d %v", code, acc)
	}
	send := `{"address":"bob@blink.sv","amountSats":100}`
	h := words.headers(t, "send", words.pub, send, now)
	if code, _ := call(t, appB, "POST", "/ledger/seed/send", send, h...); code != 200 {
		t.Fatalf("Bob's send with the words failed: %d", code)
	}
	if code, _ := call(t, appB, "POST", "/ledger/seed/send", send, h...); code != 401 {
		t.Fatalf("a replayed seed send must be refused, got %d", code)
	}

	// A different set of words is a different, empty wallet.
	other := newPhone(t)
	_, out = seedCall(t, appA, other, "GET", "/ledger/seed", "view", "", now)
	if out["data"].(map[string]interface{})["account"].(map[string]interface{})["balanceSats"].(float64) != 0 {
		t.Fatal("other words must open an empty wallet")
	}
	// A signature made for one wallet's key can't open another's.
	if code, _ := call(t, appA, "GET", "/ledger/seed", "", "X-MW-Key", other.pub,
		"X-MW-Time", h[3], "X-MW-Sig", h[5]); code != 401 {
		t.Fatalf("mismatched key and signature must be refused, got %d", code)
	}
	// Seed wallets don't use linked devices.
	if code, _ := seedCall(t, appA, words, "POST", "/ledger/seed/devices", "device", `{"publicKey":"`+words.pub+`"}`, now); code != 400 {
		t.Fatalf("seed wallets have no devices, got %d", code)
	}
	if fake.pays != 1 {
		t.Fatalf("want exactly one Blink payment, got %d", fake.pays)
	}
	// Transfers work between kinds: seed wallet -> Alice's Hub wallet.
	hub, _ := models.GetOrCreateLedgerAccount(alice, "HUB")
	tr := `{"toAccountID":"` + hub.ID + `","amountSats":50}`
	if code, out := seedCall(t, appB, words, "POST", "/ledger/seed/transfer", "transfer", tr, now); code != 200 {
		t.Fatalf("seed -> hub transfer: %d %v", code, out)
	}
	if myBalance(t, alice) != 50 {
		t.Fatalf("Alice's Hub wallet should have 50, has %d", myBalance(t, alice))
	}
}
