package mathswallet

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/Tibz-Dankan/BiTE/internal/constants"
	"github.com/Tibz-Dankan/BiTE/internal/models"
	"github.com/Tibz-Dankan/BiTE/internal/pkg/mathsciphers"
	"github.com/gofiber/fiber/v2"
)

// Level 1-2 puzzle wallets: each user has their own copy of each wallet type,
// with its own random puzzle. The puzzle's answer is the wallet's key: it is
// needed to crack the wallet the first time and for every send after that.

const puzzleKindPrefix = "puzzle-"

// puzzleWalletType finds an available wallet type (not paused) by slug.
func puzzleWalletType(slug string) (models.MathsWallet, error) {
	slug, err := normaliseSlug(slug)
	if err != nil {
		return models.MathsWallet{}, fiber.NewError(fiber.StatusNotFound, "No such wallet.")
	}
	w := models.MathsWallet{}
	found, err := w.FindBySlug(slug)
	if err != nil {
		return found, fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	if found.ID == "" || found.Status == "PAUSED" {
		return found, fiber.NewError(fiber.StatusNotFound, "This wallet isn't open right now.")
	}
	return found, nil
}

// userPuzzle returns the user's own puzzle for a wallet type, making one the
// first time. The salt ties the key hash to this user's copy.
func userPuzzle(userID string, w models.MathsWallet) (models.MathsWalletUserPuzzle, error) {
	return models.GetOrCreateUserPuzzle(userID, w.ID, func() (models.MathsWalletUserPuzzle, error) {
		salt := w.Slug + "/" + userID
		p, err := mathsciphers.GeneratePuzzle(w.Scheme, salt)
		if err != nil {
			return models.MathsWalletUserPuzzle{}, err
		}
		return models.MathsWalletUserPuzzle{Clue: p.Clue, Hint: p.Hint, AnswerSalt: salt, AnswerHash: p.AnswerHash}, nil
	})
}

type answerResult struct {
	correct      bool
	giftSats     int64
	attemptsLeft int64
}

// checkPuzzleAnswer tests a typed key against the user's puzzle (20 tries an
// hour per wallet type). The first correct answer marks the wallet cracked
// and may give the first-crack gift.
func checkPuzzleAnswer(userID string, w models.MathsWallet, p models.MathsWalletUserPuzzle, acc models.MathsLedgerAccount, answer string) (answerResult, error) {
	attempt := models.MathsWalletAttempt{}
	used, err := attempt.CountSince(userID, w.ID, time.Now().Add(-time.Hour))
	if err != nil {
		return answerResult{}, fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	if used >= constants.MATHS_WALLET_MAX_ATTEMPTS_PER_HOUR {
		return answerResult{}, fiber.NewError(fiber.StatusTooManyRequests,
			"Too many tries on this wallet. Do the maths on paper and try again in an hour.")
	}
	hash, problem := mathsciphers.HashAnswer(w.Scheme, p.AnswerSalt, answer)
	if problem != "" {
		return answerResult{}, fiber.NewError(fiber.StatusBadRequest, problem)
	}
	correct := mathsciphers.HashEqual(hash, p.AnswerHash)
	if err := attempt.Create(models.MathsWalletAttempt{UserID: userID, MathsWalletID: w.ID, Correct: correct}); err != nil {
		return answerResult{}, fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	res := answerResult{correct: correct, attemptsLeft: constants.MATHS_WALLET_MAX_ATTEMPTS_PER_HOUR - used - 1}
	if correct && p.CrackedAt == nil {
		gift, err := models.MarkPuzzleCracked(p.ID, acc.ID, constants.MATHS_WALLET_FIRST_CRACK_GIFT_SATS,
			constants.MATHS_WALLET_FIRST_CRACK_GIFTS, constants.MATHS_WALLET_PUZZLE_CAP_SATS)
		if err != nil {
			return res, fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}
		res.giftSats = gift
	}
	return res, nil
}

// requirePuzzleKey checks the "answer" field of a send/transfer from a puzzle
// wallet: the puzzle's answer is the key for every payment.
func requirePuzzleKey(c *fiber.Ctx, acc models.MathsLedgerAccount) error {
	if !strings.HasPrefix(acc.Kind, "PUZZLE:") {
		return nil
	}
	w, err := puzzleWalletType(strings.TrimPrefix(strings.ToLower(c.Params("kind")), puzzleKindPrefix))
	if err != nil {
		return err
	}
	userID, _ := c.Locals("userID").(string)
	p, err := userPuzzle(userID, w)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	var body struct {
		Answer string `json:"answer"`
	}
	_ = json.Unmarshal(c.Body(), &body)
	if strings.TrimSpace(body.Answer) == "" {
		return fiber.NewError(fiber.StatusUnauthorized, "Type this wallet's key (the puzzle's answer) to send.")
	}
	res, err := checkPuzzleAnswer(userID, w, p, acc, body.Answer)
	if err != nil {
		return err
	}
	if !res.correct {
		return fiber.NewError(fiber.StatusUnauthorized, "That's not this wallet's key. Nothing was sent.")
	}
	return nil
}

func puzzleAccount(c *fiber.Ctx) (models.MathsWallet, models.MathsWalletUserPuzzle, models.MathsLedgerAccount, error) {
	var none models.MathsLedgerAccount
	if !ledgerEnabled() {
		return models.MathsWallet{}, models.MathsWalletUserPuzzle{}, none, fiber.NewError(fiber.StatusNotFound, "Puzzle wallets aren't open yet.")
	}
	userID, _ := c.Locals("userID").(string)
	if userID == "" {
		return models.MathsWallet{}, models.MathsWalletUserPuzzle{}, none, fiber.NewError(fiber.StatusUnauthorized, "Please sign in.")
	}
	w, err := puzzleWalletType(c.Params("slug"))
	if err != nil {
		return w, models.MathsWalletUserPuzzle{}, none, err
	}
	agreement := models.MathsWalletAgreement{}
	agreed, err := agreement.AgreedWalletIDs(userID)
	if err != nil {
		return w, models.MathsWalletUserPuzzle{}, none, fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	if !agreed[w.ID] {
		return w, models.MathsWalletUserPuzzle{}, none, fiber.NewError(fiber.StatusForbidden, "Read and accept this wallet's maths facts first!")
	}
	p, err := userPuzzle(userID, w)
	if err != nil {
		return w, p, none, fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	acc, err := models.GetOrCreateLedgerAccount(userID, models.PuzzleLedgerKind(w.ID))
	if err != nil {
		return w, p, acc, fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	_ = models.RecordWalletOpen(userID, acc.Kind)
	return w, p, acc, nil
}

func puzzleView(w models.MathsWallet, p models.MathsWalletUserPuzzle, acc models.MathsLedgerAccount) (fiber.Map, error) {
	view, err := accountView(acc)
	if err != nil {
		return nil, err
	}
	gifted, err := models.CountGifts(w.ID)
	if err != nil {
		return nil, err
	}
	left := constants.MATHS_WALLET_FIRST_CRACK_GIFTS - gifted
	if left < 0 {
		left = 0
	}
	view["puzzle"] = p
	view["cracked"] = p.CrackedAt != nil
	view["giftsLeft"] = left
	view["giftSats"] = constants.MATHS_WALLET_FIRST_CRACK_GIFT_SATS
	view["ledgerKind"] = puzzleKindPrefix + w.Slug
	return view, nil
}

// GetMyPuzzleWallet shows the user's own copy of a puzzle wallet.
// GET /api/v1/mathswallet/my/:slug
var GetMyPuzzleWallet = func(c *fiber.Ctx) error {
	w, p, acc, err := puzzleAccount(c)
	if err != nil {
		return err
	}
	view, err := puzzleView(w, p, acc)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"status": "success", "data": view})
}

// CrackMyPuzzleWallet checks an answer to the user's own puzzle.
// POST /api/v1/mathswallet/my/:slug/crack  {answer}
var CrackMyPuzzleWallet = func(c *fiber.Ctx) error {
	w, p, acc, err := puzzleAccount(c)
	if err != nil {
		return err
	}
	var body struct {
		Answer string `json:"answer"`
	}
	if err := c.BodyParser(&body); err != nil || strings.TrimSpace(body.Answer) == "" || len(body.Answer) > 200 {
		return fiber.NewError(fiber.StatusBadRequest, "Type your answer first.")
	}
	userID, _ := c.Locals("userID").(string)
	res, err := checkPuzzleAnswer(userID, w, p, acc, body.Answer)
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"status": "success", "data": fiber.Map{
		"correct": res.correct, "giftSats": res.giftSats, "attemptsLeft": res.attemptsLeft,
	}})
}

// CrackRetired replaces the old shared-prize crack: every user now cracks
// their own copy of a wallet (POST /mathswallet/my/:slug/crack).
var CrackRetired = func(c *fiber.Ctx) error {
	return fiber.NewError(fiber.StatusGone, "Each player now has their own copy of this wallet. Reload the page.")
}

// AdminWalletStats gives the admin how each wallet type is used.
// GET /api/v1/mathswallet/admin/stats
var AdminWalletStats = func(c *fiber.Ctx) error {
	w := models.MathsWallet{}
	types, err := w.FindAll()
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	puzzleStats, err := models.PuzzleTypeStats()
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	byID := map[string]models.WalletTypeStats{}
	for _, s := range puzzleStats {
		byID[s.WalletID] = s
	}
	lnKinds := []string{"HUB", "SEED", "LATTICE", "HASH"}
	lnStats, err := models.LightningKindStats(lnKinds)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	downloads, err := models.AppDownloads()
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	var lnRows []fiber.Map
	for _, k := range lnStats {
		d := downloads[strings.ToLower(k.Kind)]
		lnRows = append(lnRows, fiber.Map{"kind": k.Kind, "people": k.People, "accounts": k.Accounts, "balanceSats": k.BalanceSats,
			"appPeople": d.People, "appDownloads": d.Downloads})
	}

	// "Opened every type" counts open (not paused) puzzle types per level.
	levelKinds := map[int][]string{3: {"HUB", "SEED"}, 4: {"LATTICE", "HASH"}}
	var puzzleRows []fiber.Map
	for _, t := range types {
		s := byID[t.ID]
		left := constants.MATHS_WALLET_FIRST_CRACK_GIFTS - s.Gifts
		if left < 0 {
			left = 0
		}
		puzzleRows = append(puzzleRows, fiber.Map{
			"slug": t.Slug, "title": t.Title, "level": t.Level, "scheme": t.Scheme, "status": t.Status,
			"players": s.Players, "cracked": s.Cracked, "giftsGiven": s.Gifts, "giftsLeft": left, "balanceSats": s.BalanceSats,
			"appPeople": downloads[strings.ToLower(t.Scheme)].People, "appDownloads": downloads[strings.ToLower(t.Scheme)].Downloads,
		})
		if t.Status != "PAUSED" {
			levelKinds[t.Level] = append(levelKinds[t.Level], models.PuzzleLedgerKind(t.ID))
		}
	}
	var all []string
	var levels []fiber.Map
	for level := 1; level <= 4; level++ {
		n, err := models.PeopleWhoOpenedAll(levelKinds[level])
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}
		levels = append(levels, fiber.Map{"level": level, "types": len(levelKinds[level]), "openedAll": n})
		all = append(all, levelKinds[level]...)
	}
	everything, err := models.PeopleWhoOpenedAll(all)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"status": "success", "data": fiber.Map{
		"puzzleTypes": puzzleRows, "lightning": lnRows, "levels": levels,
		"appsEnabled": apkBaseURL() != "",
		"allTypes":    len(all), "openedEverything": everything,
		"note": "Seed and Level 4 opens are counted from this update onwards.",
	}})
}
