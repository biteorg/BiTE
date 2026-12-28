//go:build integration

package mathswallet

import (
	"testing"
	"time"

	"github.com/Tibz-Dankan/BiTE/internal/models"
	"github.com/Tibz-Dankan/BiTE/internal/pkg/pqsig"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func TestPuzzleAdminStatsCountOpens(t *testing.T) {
	// Pause every existing type so only this test's types count.
	w := models.MathsWallet{}
	existing, _ := w.FindAll()
	for _, e := range existing {
		_, _ = w.SetOpenStatus(e.Slug, "PAUSED")
	}
	fake := &fakeLedgerBlink{invoiceStatus: "PENDING", payStatus: "SUCCESS", balance: 10_000_000}
	caesar := newWalletType(t, "CAESAR", "ACTIVE")
	rsa := newWalletType(t, "RSA", "ACTIVE")
	paused := newWalletType(t, "POLYNOMIAL", "PAUSED")
	if ok, err := w.SetOpenStatus(caesar.Slug, "PAUSED"); !ok || err != nil {
		t.Fatalf("an old CRACKED or ACTIVE type must be pausable: %v %v", ok, err)
	}
	_, _ = w.SetOpenStatus(caesar.Slug, "ACTIVE")

	everyone := "u-all-" + uuid.New().String()[:6]
	partial := "u-some-" + uuid.New().String()[:6]
	words := newPhone(t)
	lattice := newPQKey(t, pqsig.Lattice)
	hash := newPQKey(t, pqsig.Hash)
	now := time.Now()

	open := func(user string, all bool) {
		app := puzzleApp(t, user, fake)
		app.Post("/ledger/:kind/pq", LedgerPQ)
		for _, typ := range []models.MathsWallet{caesar, rsa} {
			agreeTo(t, user, typ)
			if code, _ := call(t, app, "GET", "/my/"+typ.Slug, ""); code != 200 {
				t.Fatalf("open %s: %d", typ.Slug, code)
			}
		}
		call(t, app, "GET", "/ledger/hub", "")
		if !all {
			return
		}
		seedCall(t, app, words, "GET", "/ledger/seed", "view", "", now)
		call(t, app, "POST", "/ledger/lattice/pq", lattice.envelope("view", "", now))
		call(t, app, "POST", "/ledger/hash/pq", hash.envelope("view", "", now))
	}
	open(everyone, true)
	open(partial, false)

	app := fiber.New()
	app.Get("/stats", AdminWalletStats)
	_, out := call(t, app, "GET", "/stats", "")
	d := out["data"].(map[string]interface{})
	levels := map[int]float64{}
	for _, l := range d["levels"].([]interface{}) {
		m := l.(map[string]interface{})
		levels[int(m["level"].(float64))] = m["openedAll"].(float64)
	}
	// Level 1 counts Caesar only (Polynomial is paused); Level 2 counts RSA.
	if levels[1] < 2 || levels[2] < 2 || levels[3] < 1 || levels[4] < 1 {
		t.Fatalf("per-level counts too low: %v", levels)
	}
	if d["openedEverything"].(float64) != 1 {
		t.Fatalf("exactly one person opened every type, got %v", d["openedEverything"])
	}
	for _, r := range d["puzzleTypes"].([]interface{}) {
		m := r.(map[string]interface{})
		if m["slug"] == caesar.Slug && (m["players"].(float64) != 2 || m["giftsLeft"].(float64) != 10) {
			t.Fatalf("caesar row wrong: %v", m)
		}
		if m["slug"] == paused.Slug && m["players"].(float64) != 0 {
			t.Fatalf("paused row wrong: %v", m)
		}
	}
	for _, r := range d["lightning"].([]interface{}) {
		m := r.(map[string]interface{})
		if m["kind"] == "SEED" && m["people"].(float64) < 1 {
			t.Fatalf("seed opens not counted: %v", m)
		}
	}
	for _, e := range existing { // put things back
		_, _ = w.SetOpenStatus(e.Slug, e.Status)
	}
}
