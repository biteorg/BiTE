//go:build integration

package mathswallet

import (
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/Tibz-Dankan/BiTE/internal/models"
	"github.com/Tibz-Dankan/BiTE/internal/pkg/mathsciphers"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func puzzleApp(t *testing.T, userID string, fake *fakeLedgerBlink) *fiber.App {
	app := ledgerApp(t, userID, fake)
	app.Get("/my/:slug", GetMyPuzzleWallet)
	app.Post("/my/:slug/crack", CrackMyPuzzleWallet)
	app.Post("/wallets/:slug/crack", CrackRetired)
	return app
}

func newWalletType(t *testing.T, scheme, status string) models.MathsWallet {
	t.Helper()
	w := models.MathsWallet{}
	saved, err := w.Save(models.MathsWallet{Slug: "t-" + uuid.New().String()[:8], Title: "Test " + scheme, Level: schemeLevel(scheme),
		Scheme: scheme, Network: "LIGHTNING", Clue: "old shared clue", AnswerHash: "x", BalanceSats: 100, Status: status})
	if err != nil {
		t.Fatal(err)
	}
	return saved
}

func agreeTo(t *testing.T, userID string, w models.MathsWallet) {
	a := models.MathsWalletAgreement{}
	if err := a.Agree(userID, w.ID); err != nil {
		t.Fatal(err)
	}
}

// solveCaesar finds the key of a user's Caesar puzzle by trying all shifts.
func solveCaesar(t *testing.T, userID string, w models.MathsWallet) string {
	t.Helper()
	p, err := userPuzzle(userID, w)
	if err != nil {
		t.Fatal(err)
	}
	for k := 1; k < 26; k++ {
		guess := mathsciphers.CaesarDecrypt(p.Clue, k)
		if h, _ := mathsciphers.HashAnswer("CAESAR", p.AnswerSalt, guess); mathsciphers.HashEqual(h, p.AnswerHash) {
			return guess
		}
	}
	t.Fatal("unsolvable")
	return ""
}

func TestPuzzleWalletIsEachUsersOwn(t *testing.T) {
	fake := &fakeLedgerBlink{invoiceStatus: "PENDING", payStatus: "SUCCESS", balance: 10_000_000}
	w := newWalletType(t, "CAESAR", "CRACKED") // an old cracked shared wallet is still a usable type
	alice, bob := "u-"+uuid.New().String()[:8], "u-"+uuid.New().String()[:8]
	appA, appB := puzzleApp(t, alice, fake), puzzleApp(t, bob, fake)

	if code, _ := call(t, appA, "GET", "/my/"+w.Slug, ""); code != 403 {
		t.Fatalf("must accept the maths facts first, got %d", code)
	}
	agreeTo(t, alice, w)
	agreeTo(t, bob, w)
	_, outA := call(t, appA, "GET", "/my/"+w.Slug, "")
	_, outB := call(t, appB, "GET", "/my/"+w.Slug, "")
	pa := outA["data"].(map[string]interface{})["puzzle"].(map[string]interface{})
	pb := outB["data"].(map[string]interface{})["puzzle"].(map[string]interface{})
	if pa["id"] == pb["id"] {
		t.Fatal("two users must get their own puzzles")
	}
	if _, again := call(t, appA, "GET", "/my/"+w.Slug, ""); again["data"].(map[string]interface{})["puzzle"].(map[string]interface{})["clue"] != pa["clue"] {
		t.Fatal("a user's puzzle must not change between visits")
	}
	if code, _ := call(t, appA, "POST", "/wallets/"+w.Slug+"/crack", `{"answer":"x"}`); code != 410 {
		t.Fatalf("old shared crack must be retired, got %d", code)
	}

	keyA := solveCaesar(t, alice, w)
	keyB := solveCaesar(t, bob, w)
	// Bob's key doesn't open Alice's wallet (unless their random words match).
	if keyA != keyB {
		_, out := call(t, appA, "POST", "/my/"+w.Slug+"/crack", `{"answer":"`+keyB+`"}`)
		if out["data"].(map[string]interface{})["correct"].(bool) {
			t.Fatal("another user's key opened Alice's wallet")
		}
	}
	_, out := call(t, appA, "POST", "/my/"+w.Slug+"/crack", `{"answer":"`+strings.ToLower(keyA)+`"}`)
	d := out["data"].(map[string]interface{})
	if !d["correct"].(bool) || d["giftSats"].(float64) != 100 {
		t.Fatalf("first crack should be correct with a 100-sat gift: %v", d)
	}
	_, out = call(t, appA, "POST", "/my/"+w.Slug+"/crack", `{"answer":"`+keyA+`"}`)
	if out["data"].(map[string]interface{})["giftSats"].(float64) != 0 {
		t.Fatal("the gift must come only once")
	}
	if b := puzzleBalance(t, alice, w); b != 100 {
		t.Fatalf("want 100 after gift, got %d", b)
	}

	kind := "puzzle-" + w.Slug
	// Receive up to the 500 cap.
	if code, _ := call(t, appA, "POST", "/ledger/"+kind+"/receive", `{"amountSats":401}`); code != 400 {
		t.Fatalf("100 + 401 > 500 must be refused, got %d", code)
	}
	// Send needs the key every time.
	if code, _ := call(t, appA, "POST", "/ledger/"+kind+"/send", `{"address":"me@blink.sv","amountSats":30}`); code != 401 {
		t.Fatalf("send without the key must be refused, got %d", code)
	}
	if code, _ := call(t, appA, "POST", "/ledger/"+kind+"/send", `{"address":"me@blink.sv","amountSats":30,"answer":"WRONGWORD"}`); code != 401 {
		t.Fatalf("send with a wrong key must be refused, got %d", code)
	}
	if code, out := call(t, appA, "POST", "/ledger/"+kind+"/send", `{"address":"me@blink.sv","amountSats":30,"answer":"`+keyA+`"}`); code != 200 {
		t.Fatalf("send with the key failed: %d %v", code, out)
	}
	if b := puzzleBalance(t, alice, w); b != 70 || fake.pays != 1 {
		t.Fatalf("want 70 and one payment, got %d and %d", b, fake.pays)
	}
	// Transfer from the puzzle wallet to Alice's Hub wallet, with the key.
	hub, _ := models.GetOrCreateLedgerAccount(alice, "HUB")
	if code, out := call(t, appA, "POST", "/ledger/"+kind+"/transfer", `{"toAccountID":"`+hub.ID+`","amountSats":20,"answer":"`+keyA+`"}`); code != 200 {
		t.Fatalf("transfer with key: %d %v", code, out)
	}
	// Bob can't touch Alice's puzzle wallet: his kind route opens his own.
	if b := puzzleBalance(t, bob, w); b != 0 {
		t.Fatalf("Bob's copy should be empty, has %d", b)
	}
	// Transfers into a puzzle wallet respect its 500 cap.
	aliceAcc, _ := models.GetOrCreateLedgerAccount(alice, models.PuzzleLedgerKind(w.ID))
	_ = aliceAcc
	if err := models.TransferLedger(hub.ID, aliceAcc.ID, 1, 500); err != nil {
		t.Fatalf("small transfer in: %v", err)
	}
}

func puzzleBalance(t *testing.T, userID string, w models.MathsWallet) int64 {
	acc, err := models.GetOrCreateLedgerAccount(userID, models.PuzzleLedgerKind(w.ID))
	if err != nil {
		t.Fatal(err)
	}
	return acc.BalanceSats
}

func TestPuzzleOnlyTenFirstCrackGifts(t *testing.T) {
	fake := &fakeLedgerBlink{invoiceStatus: "PENDING", payStatus: "SUCCESS", balance: 10_000_000}
	w := newWalletType(t, "CAESAR", "ACTIVE")
	var wg sync.WaitGroup
	var mu sync.Mutex
	total := 0.0
	for i := 0; i < 14; i++ {
		user := fmt.Sprintf("g%d-%s", i, uuid.New().String()[:6])
		agreeTo(t, user, w)
		key := solveCaesar(t, user, w)
		app := puzzleApp(t, user, fake)
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, out := call(t, app, "POST", "/my/"+w.Slug+"/crack", `{"answer":"`+key+`"}`)
			mu.Lock()
			total += out["data"].(map[string]interface{})["giftSats"].(float64)
			mu.Unlock()
		}()
	}
	wg.Wait()
	if total != 1000 {
		t.Fatalf("want exactly 10 gifts of 100 (1000 sats), got %v", total)
	}
	if n, _ := models.CountGifts(w.ID); n != 10 {
		t.Fatalf("want 10 gifts recorded, got %d", n)
	}
}

func TestPuzzlePausedTypeIsClosed(t *testing.T) {
	fake := &fakeLedgerBlink{}
	w := newWalletType(t, "RSA", "PAUSED")
	user := "u-" + uuid.New().String()[:8]
	agreeTo(t, user, w)
	app := puzzleApp(t, user, fake)
	if code, _ := call(t, app, "GET", "/my/"+w.Slug, ""); code != 404 {
		t.Fatalf("paused wallet should be closed, got %d", code)
	}
	if code, _ := call(t, app, "GET", "/ledger/puzzle-"+w.Slug, ""); code != 404 {
		t.Fatalf("paused wallet's ledger should be closed, got %d", code)
	}
}
