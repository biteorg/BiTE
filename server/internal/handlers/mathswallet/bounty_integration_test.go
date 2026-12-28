//go:build integration

package mathswallet

import (
	"encoding/hex"
	"testing"

	"github.com/Tibz-Dankan/BiTE/internal/models"
	"github.com/Tibz-Dankan/BiTE/internal/pkg/hubsig"
	"github.com/Tibz-Dankan/BiTE/internal/pkg/pqsig"
	"github.com/btcsuite/btcd/btcec/v2/schnorr"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func TestPQBountyKeysAreValid(t *testing.T) {
	for _, kind := range bountyKinds {
		pub, err := newBountyPublicKey(kind)
		if err != nil {
			t.Fatal(err)
		}
		switch kind {
		case "HUB", "SEED":
			if _, err := hubsig.NormaliseKey(pub); err != nil {
				t.Fatalf("%s key invalid: %v", kind, err)
			}
		default:
			if _, err := pqsig.ParseKey(kind, pub); err != nil {
				t.Fatalf("%s key invalid: %v", kind, err)
			}
		}
	}
}

func TestPQBountiesPayOnceToTheCracker(t *testing.T) {
	// Pretend we "cracked" each bounty: the test makes the keys, so it knows them.
	schnorrKey := newPhone(t)
	lattice := newPQKey(t, pqsig.Lattice)
	hash := newPQKey(t, pqsig.Hash)
	old := bountyMaker
	bountyMaker = func(kind string) (string, error) {
		switch kind {
		case "LATTICE":
			return hex.EncodeToString(lattice.pub), nil
		case "HASH":
			return hex.EncodeToString(hash.pub), nil
		}
		return schnorrKey.pub, nil
	}
	t.Cleanup(func() { bountyMaker = old })
	// Start clean so this test makes the bounties.
	models.Db().Exec(`DELETE FROM maths_wallet_bounties`)

	fake := &fakeLedgerBlink{balance: 10_000_000}
	winner, other := "u-"+uuid.New().String()[:8], "u-"+uuid.New().String()[:8]
	appW, appO := ledgerApp(t, winner, fake), ledgerApp(t, other, fake)
	for _, a := range []*fiber.App{appW, appO} {
		a.Get("/bounties", GetBounties)
		a.Post("/bounties/:kind/claim", ClaimBounty)
	}
	code, out := call(t, appW, "GET", "/bounties", "")
	if code != 200 || len(out["data"].([]interface{})) != 4 {
		t.Fatalf("bounties: %d %v", code, out)
	}

	sign := func(kind, userID string) string {
		msg := BountyMessage(kind, userID)
		switch kind {
		case "LATTICE":
			return hex.EncodeToString(lattice.sign(msg))
		case "HASH":
			return hex.EncodeToString(hash.sign(msg))
		}
		sig, err := schnorr.Sign(schnorrKey.priv, msg[:])
		if err != nil {
			t.Fatal(err)
		}
		return hex.EncodeToString(sig.Serialize())
	}

	for _, kind := range bountyKinds {
		path := "/bounties/" + kind + "/claim"
		// A signature made for someone else's account doesn't pay you.
		if code, _ := call(t, appO, "POST", path, `{"signature":"`+sign(kind, winner)+`"}`); code != 401 {
			t.Fatalf("%s: a claim signed for another user must be refused, got %d", kind, code)
		}
		if code, _ := call(t, appO, "POST", path, `{"signature":"00"}`); code != 401 {
			t.Fatalf("%s: junk signature must be refused, got %d", kind, code)
		}
		if code, out := call(t, appW, "POST", path, `{"signature":"`+sign(kind, winner)+`"}`); code != 200 {
			t.Fatalf("%s: real claim failed: %d %v", kind, code, out)
		}
		if code, _ := call(t, appO, "POST", path, `{"signature":"`+sign(kind, other)+`"}`); code != 409 {
			t.Fatalf("%s: a second claim must be refused, got %d", kind, code)
		}
	}
	hub, _ := models.GetOrCreateLedgerAccount(winner, "HUB")
	if hub.BalanceSats != 2000 {
		t.Fatalf("winner should have 4 x 500 = 2000 sats, has %d", hub.BalanceSats)
	}
	if b, _ := models.GetOrCreateLedgerAccount(other, "HUB"); b.BalanceSats != 0 {
		t.Fatalf("the other user must get nothing, has %d", b.BalanceSats)
	}
	models.Db().Exec(`DELETE FROM maths_wallet_bounties`)
}
