package mathswallet

import (
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Tibz-Dankan/BiTE/internal/constants"
	"github.com/Tibz-Dankan/BiTE/internal/events"
	"github.com/Tibz-Dankan/BiTE/internal/models"
	"github.com/Tibz-Dankan/BiTE/internal/pkg/mathsciphers"
	"github.com/Tibz-Dankan/BiTE/internal/types"
	"github.com/gofiber/fiber/v2"
)

// CrackWallet checks an answer. The first correct answer cracks the wallet and
// creates a capped payout to the cracker's verified Lightning address.
var CrackWallet = func(c *fiber.Ctx) error {
	userID, _ := c.Locals("userID").(string)
	slug, err := normaliseSlug(c.Params("slug"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	var body struct {
		Answer string `json:"answer"`
	}
	if err := c.BodyParser(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body!")
	}
	if strings.TrimSpace(body.Answer) == "" || len(body.Answer) > 200 {
		return fiber.NewError(fiber.StatusBadRequest, "Type your answer first.")
	}

	wallet := models.MathsWallet{}
	agreement := models.MathsWalletAgreement{}
	attempt := models.MathsWalletAttempt{}
	payout := models.MathsWalletPayout{}

	found, err := wallet.FindBySlug(slug)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	if found.ID == "" {
		return fiber.NewError(fiber.StatusNotFound, "Wallet not found!")
	}
	if found.Status == "CRACKED" {
		return fiber.NewError(fiber.StatusConflict, "This wallet has already been cracked!")
	}
	if found.Status != "ACTIVE" {
		return fiber.NewError(fiber.StatusConflict, "This wallet is not open for cracking right now.")
	}

	agreed, err := agreement.AgreedWalletIDs(userID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	if !agreed[found.ID] {
		return fiber.NewError(fiber.StatusForbidden, "Read and accept this wallet's maths facts first!")
	}

	used, err := attempt.CountSince(userID, found.ID, time.Now().Add(-time.Hour))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	if used >= constants.MATHS_WALLET_MAX_ATTEMPTS_PER_HOUR {
		return fiber.NewError(fiber.StatusTooManyRequests,
			"Too many attempts on this wallet. Do the maths on paper and try again in an hour.")
	}

	// Each scheme has its own kind of answer: letters for Caesar, a whole
	// number for Pythagoras and polynomial chains.
	var given string
	switch found.Scheme {
	case "BRAINWALLET":
		if mathsciphers.NormalisePhrase(body.Answer) == "" {
			return fiber.NewError(fiber.StatusBadRequest, "Type the phrase you think made the key.")
		}
		given = mathsciphers.PhraseAnswerHash(found.Slug, body.Answer)
	case "PYTHAGORAS", "POLYNOMIAL", "RSA":
		n := mathsciphers.NormaliseInteger(body.Answer)
		if n == "" {
			return fiber.NewError(fiber.StatusBadRequest, "Type your answer as a whole number, like 29.")
		}
		value, _ := strconv.ParseInt(n, 10, 64)
		given = mathsciphers.IntegerAnswerHash(found.Slug, value)
	default:
		if mathsciphers.NormaliseLetters(body.Answer) == "" {
			return fiber.NewError(fiber.StatusBadRequest, "Type your answer using letters A to Z.")
		}
		given = mathsciphers.AnswerHash(found.Slug, body.Answer)
	}
	correct := mathsciphers.HashEqual(given, found.AnswerHash)
	if err := attempt.Create(models.MathsWalletAttempt{
		UserID: userID, MathsWalletID: found.ID, Correct: correct,
	}); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	if !correct {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"status":  "success",
			"message": "Not quite. Check your working and try again.",
			"data": fiber.Map{
				"correct":      false,
				"attemptsLeft": constants.MATHS_WALLET_MAX_ATTEMPTS_PER_HOUR - used - 1,
			},
		})
	}

	won, balance, err := wallet.TryMarkCracked(found.ID, userID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	if !won {
		return fiber.NewError(fiber.StatusConflict, "Correct, but someone cracked it moments before you!")
	}

	amount := balance
	if limit := maxPayoutSats(); amount > limit {
		amount = limit
	}

	var created *models.MathsWalletPayout
	if amount > 0 {
		p, err := payout.Create(models.MathsWalletPayout{
			MathsWalletID: found.ID, UserID: userID, AmountSats: amount, Status: "PENDING",
		})
		if err != nil {
			log.Printf("Maths wallet %s cracked by %s but payout row failed: %v", found.Slug, userID, err)
			return fiber.NewError(fiber.StatusInternalServerError, "Cracked! But recording your prize failed; tell the admin.")
		}
		created = &p
		events.EB.Publish("MAKE_MATHS_WALLET_PAYOUT", types.MathsWalletPayoutEventData{PayoutID: p.ID})
	}

	log.Printf("Maths wallet %s cracked by user %s (prize %d sats)", found.Slug, userID, amount)

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "success",
		"message": "You cracked it!",
		"data": fiber.Map{
			"correct":    true,
			"amountSats": amount,
			"payout":     created,
		},
	})
}

// ClaimWalletPayout retries a HELD or FAILED prize for the user who cracked
// the wallet (e.g. after they verify a Lightning address).
var ClaimWalletPayout = func(c *fiber.Ctx) error {
	userID, _ := c.Locals("userID").(string)
	slug, err := normaliseSlug(c.Params("slug"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	wallet := models.MathsWallet{}
	payout := models.MathsWalletPayout{}

	found, err := wallet.FindBySlug(slug)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	if found.ID == "" {
		return fiber.NewError(fiber.StatusNotFound, "Wallet not found!")
	}
	latest, err := payout.LatestForWallet(found.ID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	if latest.ID == "" || latest.UserID != userID {
		return fiber.NewError(fiber.StatusNotFound, "No prize of yours on this wallet.")
	}
	ok, err := payout.ClaimForRetry(latest.ID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	if !ok {
		return fiber.NewError(fiber.StatusConflict, "This prize is already being paid or was paid.")
	}
	events.EB.Publish("MAKE_MATHS_WALLET_PAYOUT", types.MathsWalletPayoutEventData{PayoutID: latest.ID})

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "success",
		"message": "Prize claim started. Check your Lightning wallet shortly.",
		"data":    nil,
	})
}
