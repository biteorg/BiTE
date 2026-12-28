//go:build integration

package mathswallet

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"testing"
	"time"

	"github.com/Tibz-Dankan/BiTE/internal/pkg/hubsig"
	"github.com/Tibz-Dankan/BiTE/internal/pkg/pqsig"
	"github.com/cloudflare/circl/sign/mldsa/mldsa44"
	"github.com/cloudflare/circl/sign/slhdsa"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// pqKey signs envelopes like a Level 4 wallet in the browser.
type pqKey struct {
	kind string
	pub  []byte
	sign func(msg [32]byte) []byte
}

func newPQKey(t *testing.T, kind string) pqKey {
	t.Helper()
	switch kind {
	case pqsig.Lattice:
		pk, sk, _ := mldsa44.GenerateKey(rand.Reader)
		return pqKey{kind, pk.Bytes(), func(m [32]byte) []byte {
			sig := make([]byte, mldsa44.SignatureSize)
			if err := mldsa44.SignTo(sk, m[:], nil, true, sig); err != nil {
				t.Fatal(err)
			}
			return sig
		}}
	default:
		pk, sk, err := slhdsa.GenerateKey(rand.Reader, slhdsa.SHA2_128s)
		if err != nil {
			t.Fatal(err)
		}
		pub, _ := pk.MarshalBinary()
		return pqKey{kind, pub, func(m [32]byte) []byte {
			sig, err := slhdsa.SignRandomized(&sk, rand.Reader, slhdsa.NewMessage(m[:]), nil)
			if err != nil {
				t.Fatal(err)
			}
			return sig
		}}
	}
}

func (k pqKey) envelope(action, payload string, at time.Time) string {
	msg := hubsig.Message(action, pqsig.KeyID(k.pub), at.Unix(), []byte(payload))
	b, _ := json.Marshal(map[string]interface{}{"action": action, "time": at.Unix(), "pub": hex.EncodeToString(k.pub),
		"payload": payload, "sig": hex.EncodeToString(k.sign(msg))})
	return string(b)
}

func pqApp(t *testing.T, userID string, fake *fakeLedgerBlink) *fiber.App {
	app := ledgerApp(t, userID, fake)
	app.Post("/ledger/:kind/pq", LedgerPQ)
	return app
}

func TestPQWallets(t *testing.T) {
	for _, kind := range []string{pqsig.Lattice, pqsig.Hash} {
		t.Run(kind, func(t *testing.T) {
			fake := &fakeLedgerBlink{invoiceStatus: "PENDING", payStatus: "SUCCESS", balance: 10_000_000}
			alice, bob := "u-"+uuid.New().String()[:8], "u-"+uuid.New().String()[:8]
			appA, appB := pqApp(t, alice, fake), pqApp(t, bob, fake)
			path := "/ledger/" + map[string]string{pqsig.Lattice: "lattice", pqsig.Hash: "hash"}[kind]
			key := newPQKey(t, kind)
			now := time.Now()

			if code, _ := call(t, appA, "GET", path, ""); code != 401 {
				t.Fatalf("plain GET must be refused, got %d", code)
			}
			code, out := call(t, appA, "POST", path+"/pq", key.envelope("view", "", now))
			if code != 200 {
				t.Fatalf("view: %d %v", code, out)
			}
			accID := out["data"].(map[string]interface{})["account"].(map[string]interface{})["id"]

			code, out = call(t, appA, "POST", path+"/pq", key.envelope("receive", `{"amountSats":200}`, now))
			if code != 201 {
				t.Fatalf("receive: %d %v", code, out)
			}
			inv := out["data"].(map[string]interface{})["id"].(string)
			fake.invoiceStatus = "PAID"
			if code, _ := call(t, appA, "POST", path+"/pq", key.envelope("invoice", `{"id":"`+inv+`"}`, now)); code != 200 {
				t.Fatalf("invoice: %d", code)
			}

			// Same words (same key), different BHS user: same wallet.
			_, out = call(t, appB, "POST", path+"/pq", key.envelope("view", "", now))
			acc := out["data"].(map[string]interface{})["account"].(map[string]interface{})
			if acc["id"] != accID || acc["balanceSats"].(float64) != 200 {
				t.Fatalf("Bob with the same key should see the same 200-sat wallet: %v", acc)
			}

			send := key.envelope("send", `{"address":"me@blink.sv","amountSats":50}`, now)
			if code, out := call(t, appB, "POST", path+"/pq", send); code != 200 {
				t.Fatalf("send: %d %v", code, out)
			}
			if code, _ := call(t, appB, "POST", path+"/pq", send); code != 401 {
				t.Fatalf("replayed send must be refused, got %d", code)
			}
			// Tampered payload: signature no longer fits.
			var env map[string]interface{}
			_ = json.Unmarshal([]byte(key.envelope("send", `{"address":"me@blink.sv","amountSats":5}`, now)), &env)
			env["payload"] = `{"address":"me@blink.sv","amountSats":150}`
			tampered, _ := json.Marshal(env)
			if code, _ := call(t, appA, "POST", path+"/pq", string(tampered)); code != 401 {
				t.Fatalf("tampered amount must be refused, got %d", code)
			}
			if code, _ := call(t, appA, "POST", path+"/pq", key.envelope("send", `{"address":"me@blink.sv","amountSats":5}`, now.Add(-10*time.Minute))); code != 401 {
				t.Fatalf("stale signature must be refused, got %d", code)
			}
			if fake.pays != 1 {
				t.Fatalf("want exactly one payment, got %d", fake.pays)
			}
			// Another key is another, empty wallet.
			_, out = call(t, appA, "POST", path+"/pq", newPQKey(t, kind).envelope("view", "", now))
			if out["data"].(map[string]interface{})["account"].(map[string]interface{})["balanceSats"].(float64) != 0 {
				t.Fatal("other words must open an empty wallet")
			}
		})
	}
}
