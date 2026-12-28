package mathswallet

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/Tibz-Dankan/BiTE/internal/constants"
	"github.com/Tibz-Dankan/BiTE/internal/models"
	"github.com/Tibz-Dankan/BiTE/internal/pkg/hubsig"
	"github.com/Tibz-Dankan/BiTE/internal/pkg/pqsig"
	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcd/btcec/v2/schnorr"
	"github.com/cloudflare/circl/sign/mldsa/mldsa44"
	"github.com/cloudflare/circl/sign/slhdsa"
	"github.com/gofiber/fiber/v2"
)

// Bounties: one 500-sat prize per Level 3-4 wallet type for whoever cracks it.
// A key pair is made once; the private key is never stored, logged or
// returned, so it is gone when the function returns. Claiming means signing
// hubsig.Message("bounty", KIND, 0, <your BHS user ID>) with that key.

var bountyKinds = []string{"HUB", "SEED", "LATTICE", "HASH"}

// newBountyPublicKey makes a fresh key for the kind and returns only the public half.
func newBountyPublicKey(kind string) (string, error) {
	switch kind {
	case "HUB", "SEED":
		priv, err := btcec.NewPrivateKey()
		if err != nil {
			return "", err
		}
		pub := hex.EncodeToString(schnorr.SerializePubKey(priv.PubKey()))
		priv.Zero()
		return pub, nil
	case "LATTICE":
		pk, _, err := mldsa44.GenerateKey(rand.Reader)
		if err != nil {
			return "", err
		}
		return hex.EncodeToString(pk.Bytes()), nil
	case "HASH":
		pk, _, err := slhdsa.GenerateKey(rand.Reader, slhdsa.SHA2_128s)
		if err != nil {
			return "", err
		}
		b, err := pk.MarshalBinary()
		return hex.EncodeToString(b), err
	}
	return "", errors.New("no bounty for this wallet")
}

// BountyMessage is the 32-byte hash a claimant signs.
func BountyMessage(kind, userID string) [32]byte {
	return hubsig.Message("bounty", kind, 0, []byte(userID))
}

func verifyBountyClaim(kind, publicKey, sigHex string, msg [32]byte) bool {
	switch kind {
	case "HUB", "SEED":
		return hubsig.Verify(publicKey, sigHex, msg) == nil
	case "LATTICE", "HASH":
		pub, err := pqsig.ParseKey(kind, publicKey)
		return err == nil && pqsig.Verify(kind, pub, sigHex, msg) == nil
	}
	return false
}

var bountyMaker = newBountyPublicKey // a seam for tests

func bountyView(b models.MathsWalletBounty, userID string) fiber.Map {
	msg := BountyMessage(b.Kind, userID)
	return fiber.Map{
		"kind": b.Kind, "publicKey": b.PublicKey, "amountSats": b.AmountSats,
		"createdAt": b.CreatedAt, "claimedAt": b.ClaimedAt, "claimed": b.ClaimedAt != nil,
		"messageToSign": hex.EncodeToString(msg[:]),
	}
}

// GetBounties lists the Level 3-4 bounties, with the message the caller would sign.
// GET /api/v1/mathswallet/bounties
var GetBounties = func(c *fiber.Ctx) error {
	userID, _ := c.Locals("userID").(string)
	var out []fiber.Map
	for _, kind := range bountyKinds {
		b, err := models.EnsureBounty(kind, constants.MATHS_WALLET_BOUNTY_SATS, func() (string, error) { return bountyMaker(kind) })
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}
		out = append(out, bountyView(b, userID))
	}
	return c.JSON(fiber.Map{"status": "success", "data": out})
}

// ClaimBounty pays the bounty to whoever signs the claim with its key.
// POST /api/v1/mathswallet/bounties/:kind/claim  {signature}
var ClaimBounty = func(c *fiber.Ctx) error {
	if !ledgerEnabled() {
		return fiber.NewError(fiber.StatusNotFound, "Lightning Maths Wallets aren't open yet.")
	}
	userID, _ := c.Locals("userID").(string)
	if userID == "" {
		return fiber.NewError(fiber.StatusUnauthorized, "Please sign in.")
	}
	kind := strings.ToUpper(c.Params("kind"))
	known := false
	for _, k := range bountyKinds {
		known = known || k == kind
	}
	if !known {
		return fiber.NewError(fiber.StatusNotFound, "No such bounty.")
	}
	var body struct {
		Signature string `json:"signature"`
	}
	if err := c.BodyParser(&body); err != nil || strings.TrimSpace(body.Signature) == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Paste the signature (hex).")
	}
	b, err := models.EnsureBounty(kind, constants.MATHS_WALLET_BOUNTY_SATS, func() (string, error) { return bountyMaker(kind) })
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	if b.ClaimedAt != nil {
		return fiber.NewError(fiber.StatusConflict, models.ErrBountyClaimed.Error())
	}

	// Count claims with the attempts table, keyed by the bounty.
	attempt := models.MathsWalletAttempt{}
	key := "bounty:" + kind
	used, err := attempt.CountSince(userID, key, time.Now().Add(-time.Hour))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	if used >= constants.MATHS_WALLET_BOUNTY_CLAIMS_PER_HOUR {
		return fiber.NewError(fiber.StatusTooManyRequests, "Too many claims this hour.")
	}
	ok := verifyBountyClaim(kind, b.PublicKey, body.Signature, BountyMessage(kind, userID))
	if err := attempt.Create(models.MathsWalletAttempt{UserID: userID, MathsWalletID: key, Correct: ok}); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "That signature doesn't match the bounty key. The maths holds.")
	}
	hub, err := models.GetOrCreateLedgerAccount(userID, "HUB")
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	paid, err := models.ClaimBounty(kind, userID, hub.ID)
	if errors.Is(err, models.ErrBountyClaimed) {
		return fiber.NewError(fiber.StatusConflict, err.Error())
	}
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"status": "success", "message": "You cracked it! The bounty is in your Hub wallet.",
		"data": fiber.Map{"paidSats": paid}})
}
