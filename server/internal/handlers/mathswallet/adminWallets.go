package mathswallet

import (
	"strings"

	"github.com/Tibz-Dankan/BiTE/internal/models"
	"github.com/Tibz-Dankan/BiTE/internal/pkg/mathsciphers"
	"github.com/gofiber/fiber/v2"
)

type adminWalletView struct {
	models.MathsWallet
	CrackedByUserID string                    `json:"crackedByUserID"`
	LatestPayout    *models.MathsWalletPayout `json:"latestPayout,omitempty"`
}

// AdminGetWallets lists every wallet with who cracked it and its latest payout.
var AdminGetWallets = func(c *fiber.Ctx) error {
	wallet := models.MathsWallet{}
	payout := models.MathsWalletPayout{}

	wallets, err := wallet.FindAll()
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	views := make([]adminWalletView, 0, len(wallets))
	for _, w := range wallets {
		v := adminWalletView{MathsWallet: w, CrackedByUserID: w.CrackedByUserID}
		if p, err := payout.LatestForWallet(w.ID); err == nil && p.ID != "" {
			v.LatestPayout = &p
		}
		views = append(views, v)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "success",
		"message": "Wallets fetched successfully!",
		"data":    views,
		"meta":    fiber.Map{"maxPayoutSats": maxPayoutSats()},
	})
}

type putWalletInput struct {
	Title       string `json:"title"`
	Level       int    `json:"level"`
	Scheme      string `json:"scheme"`
	Network     string `json:"network"`
	Answer      string `json:"answer"`
	Shift       int    `json:"shift"`
	Hint        string `json:"hint"`
	BalanceSats int64  `json:"balanceSats"`
	Status      string `json:"status"`
	InfoSlug    string `json:"infoSlug"`
	FactsSlug   string `json:"factsSlug"`
}

// AdminPutWallet creates a wallet or sets a NEW puzzle on an existing one.
// The answer is never stored, only its hash; the clue is computed here.
var AdminPutWallet = func(c *fiber.Ctx) error {
	slug, err := normaliseSlug(c.Params("slug"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	var in putWalletInput
	if err := c.BodyParser(&in); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body!")
	}

	in.Title = strings.TrimSpace(in.Title)
	in.Scheme = strings.ToUpper(strings.TrimSpace(in.Scheme))
	in.Network = strings.ToUpper(strings.TrimSpace(in.Network))
	in.Status = strings.ToUpper(strings.TrimSpace(in.Status))
	if in.Network == "" {
		in.Network = "LIGHTNING"
	}

	switch {
	case in.Title == "" || len(in.Title) > 200:
		return fiber.NewError(fiber.StatusBadRequest, "Title is required (max 200 characters)!")
	case in.Level < 1 || in.Level > 4:
		return fiber.NewError(fiber.StatusBadRequest, "Level must be 1 to 4!")
	case in.Scheme != "CAESAR":
		return fiber.NewError(fiber.StatusBadRequest, "Only the CAESAR scheme is available so far!")
	case in.Network != "LIGHTNING" && in.Network != "MAINCHAIN":
		return fiber.NewError(fiber.StatusBadRequest, "Network must be LIGHTNING or MAINCHAIN!")
	case in.Status != "ACTIVE" && in.Status != "PAUSED":
		return fiber.NewError(fiber.StatusBadRequest, "Status must be ACTIVE or PAUSED!")
	case len(mathsciphers.NormaliseLetters(in.Answer)) < 3 || len(in.Answer) > 120:
		return fiber.NewError(fiber.StatusBadRequest, "Answer needs at least 3 letters (max 120 characters)!")
	case in.Shift < 1 || in.Shift > 25:
		return fiber.NewError(fiber.StatusBadRequest, "Caesar shift must be 1 to 25!")
	case in.BalanceSats < 0 || in.BalanceSats > 100000:
		return fiber.NewError(fiber.StatusBadRequest, "Balance must be 0 to 100000 sats!")
	case len(in.Hint) > 2000:
		return fiber.NewError(fiber.StatusBadRequest, "Hint is too long!")
	}
	for _, s := range []string{in.InfoSlug, in.FactsSlug} {
		if s != "" {
			if _, err := normaliseSlug(s); err != nil {
				return fiber.NewError(fiber.StatusBadRequest, "Info/facts page: "+err.Error())
			}
		}
	}

	wallet := models.MathsWallet{}
	payout := models.MathsWalletPayout{}
	existing, err := wallet.FindBySlug(slug)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	if existing.ID != "" {
		latest, err := payout.LatestForWallet(existing.ID)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}
		if latest.ID != "" && latest.Status != "COMPLETED" {
			return fiber.NewError(fiber.StatusConflict,
				"This wallet's last prize ("+latest.Status+") is not paid yet. Settle it before setting a new puzzle.")
		}
	}

	saved, err := wallet.Save(models.MathsWallet{
		Slug:        slug,
		Title:       in.Title,
		Level:       in.Level,
		Scheme:      in.Scheme,
		Network:     in.Network,
		Clue:        mathsciphers.CaesarEncrypt(in.Answer, in.Shift),
		Hint:        strings.TrimSpace(in.Hint),
		AnswerHash:  mathsciphers.AnswerHash(slug, in.Answer),
		BalanceSats: in.BalanceSats,
		Status:      in.Status,
		InfoSlug:    in.InfoSlug,
		FactsSlug:   in.FactsSlug,
	})
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "success",
		"message": "Wallet saved with a new puzzle!",
		"data":    adminWalletView{MathsWallet: saved},
	})
}

// AdminSetWalletStatus pauses or reopens a wallet without changing its puzzle.
var AdminSetWalletStatus = func(c *fiber.Ctx) error {
	slug, err := normaliseSlug(c.Params("slug"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	var in struct {
		Status string `json:"status"`
	}
	if err := c.BodyParser(&in); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body!")
	}
	status := strings.ToUpper(strings.TrimSpace(in.Status))
	if status != "ACTIVE" && status != "PAUSED" {
		return fiber.NewError(fiber.StatusBadRequest, "Status must be ACTIVE or PAUSED!")
	}
	wallet := models.MathsWallet{}
	ok, err := wallet.SetOpenStatus(slug, status)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	if !ok {
		return fiber.NewError(fiber.StatusConflict, "Wallet not found or already cracked (set a new puzzle instead).")
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "success",
		"message": "Wallet is now " + status + ".",
		"data":    nil,
	})
}
