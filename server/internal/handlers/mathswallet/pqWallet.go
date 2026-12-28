package mathswallet

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"

	"github.com/Tibz-Dankan/BiTE/internal/constants"
	"github.com/Tibz-Dankan/BiTE/internal/models"
	"github.com/Tibz-Dankan/BiTE/internal/pkg/hubsig"
	"github.com/Tibz-Dankan/BiTE/internal/pkg/pqsig"
	"github.com/gofiber/fiber/v2"
)

// Level 4 wallets (Lattice: ML-DSA-44, Hash: SLH-DSA-SHA2-128s). Like the
// Seed wallet, 12 words make the key and the key owns the wallet. Their
// public keys and signatures (1-16 KB) are too big for request headers, so
// every request is one POST whose body is an envelope:
//
//	{"action": "view|receive|invoice|send|transfer", "time": <unix>,
//	 "pub": "<hex public key>", "payload": "<the request's own JSON>",
//	 "sig": "<hex signature over hubsig.Message(action, keyID, time, payload)>"}
//
// After checking it, the payload becomes the request body and the usual
// ledger handler runs.

var pqKinds = map[string]bool{pqsig.Lattice: true, pqsig.Hash: true}

func pqOwner(kind, keyID string) string { return "pq:" + strings.ToLower(kind) + ":" + keyID }

// LedgerPQ checks a Level 4 envelope and runs the matching ledger action.
// POST /api/v1/mathswallet/ledger/:kind/pq
var LedgerPQ = func(c *fiber.Ctx) error {
	if !ledgerEnabled() {
		return fiber.NewError(fiber.StatusNotFound, "Lightning Maths Wallets aren't open yet.")
	}
	kind := strings.ToUpper(c.Params("kind"))
	if !pqKinds[kind] {
		return fiber.NewError(fiber.StatusNotFound, "No such wallet.")
	}
	var env struct {
		Action  string `json:"action"`
		Time    int64  `json:"time"`
		Pub     string `json:"pub"`
		Payload string `json:"payload"`
		Sig     string `json:"sig"`
	}
	if err := json.Unmarshal(c.Body(), &env); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body!")
	}
	handler := map[string]fiber.Handler{
		"view": GetLedgerAccount, "receive": CreateLedgerInvoice, "invoice": GetLedgerInvoice,
		"send": SendLedgerToBlink, "transfer": TransferLedger,
	}[env.Action]
	if handler == nil {
		return fiber.NewError(fiber.StatusBadRequest, "Unknown action.")
	}
	pub, err := pqsig.ParseKey(kind, env.Pub)
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "Open the wallet with its words first.")
	}
	if d := timeNow().Unix() - env.Time; d > constants.MATHS_WALLET_SIGNATURE_WINDOW_SECONDS || d < -constants.MATHS_WALLET_SIGNATURE_WINDOW_SECONDS {
		return fiber.NewError(fiber.StatusUnauthorized, "Your device's clock is too far off. Check its date and time.")
	}
	keyID := pqsig.KeyID(pub)
	if err := pqsig.Verify(kind, pub, env.Sig, hubsig.Message(env.Action, keyID, env.Time, []byte(env.Payload))); err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "The signature doesn't match. Nothing was done.")
	}
	if moneyActions[env.Action] {
		// Store a hash of the (large) signature to stop replays.
		sum := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(env.Sig))))
		fresh, err := models.UseSignature(hex.EncodeToString(sum[:]), "", timeNow())
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}
		if !fresh {
			return fiber.NewError(fiber.StatusUnauthorized, "That approval was already used. Nothing was sent.")
		}
	}
	if env.Action == "invoice" {
		var p struct {
			ID string `json:"id"`
		}
		_ = json.Unmarshal([]byte(env.Payload), &p)
		c.Locals("invoiceID", p.ID)
	}
	c.Locals("pqOwner", pqOwner(kind, keyID))
	c.Request().SetBody([]byte(env.Payload))
	return handler(c)
}
