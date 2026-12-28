package mathswallet

import (
	"errors"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Tibz-Dankan/BiTE/internal/constants"
	"github.com/Tibz-Dankan/BiTE/internal/models"
	"github.com/Tibz-Dankan/BiTE/internal/pkg"
	"github.com/Tibz-Dankan/BiTE/internal/pkg/hubsig"
	"github.com/Tibz-Dankan/BiTE/internal/types"
	"github.com/gofiber/fiber/v2"
)

// Lightning Maths Wallets: balances held on BHS, real sats moved by BiTE's
// Blink wallet. Off unless MATHS_WALLETS_LEDGER=on.

// ledgerBlink is the part of the Blink client the ledger uses (a seam for tests).
type ledgerBlink interface {
	CreateInvoiceOnBehalfOfRecipient(recipientWalletID string, amountSats int64, memo string, expiresInMinutes int) (*pkg.LnInvoice, error)
	GetInvoicePaymentStatus(paymentRequest string) (string, error)
	CheckLightningAddressAvailability(lnAddress string) (*types.LightningAddressInfo, error)
	PayLightningAddress(fromWalletID, address string, amountSats int64, memo string) (*pkg.BlinkPayResult, error)
	GetWalletBalance(walletID string) (int64, error)
}

var newLedgerBlink = func() ledgerBlink { return pkg.NewBlinkClient() }

// ledgerKinds are the wallets that hold a Lightning balance.
var ledgerKinds = map[string]bool{"HUB": true, "SEED": true, "LATTICE": true, "HASH": true}

// signedKinds are wallets whose sends must be signed by a registered device key.
var signedKinds = map[string]bool{"HUB": true}

func newDeviceDelay() time.Duration {
	if v, err := strconv.ParseInt(os.Getenv("MATHS_WALLET_NEW_DEVICE_HOURS"), 10, 64); err == nil && v >= 0 {
		return time.Duration(v) * time.Hour
	}
	return constants.MATHS_WALLET_DEFAULT_NEW_DEVICE_HOURS * time.Hour
}

// requireSignature checks the X-MW-Key / X-MW-Time / X-MW-Sig headers: a live
// device of this wallet signed exactly this action and body, recently, once.
func requireSignature(c *fiber.Ctx, acc models.MathsLedgerAccount, action string) error {
	if !signedKinds[acc.Kind] {
		return nil
	}
	key, err := hubsig.NormaliseKey(c.Get("X-MW-Key"))
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "This needs to be approved by your wallet's key.")
	}
	dev, err := models.FindActiveDevice(acc.ID, key)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	if dev.ID == "" {
		return fiber.NewError(fiber.StatusUnauthorized, "This phone isn't linked to your wallet. Set it up again.")
	}
	now := timeNow()
	if now.Before(dev.CanSendAt) {
		return fiber.NewError(fiber.StatusForbidden, "This phone was added recently. It can send from "+dev.CanSendAt.UTC().Format("2 Jan 15:04 UTC")+".")
	}
	ts, err := strconv.ParseInt(c.Get("X-MW-Time"), 10, 64)
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "Missing signature time.")
	}
	if d := now.Unix() - ts; d > constants.MATHS_WALLET_SIGNATURE_WINDOW_SECONDS || d < -constants.MATHS_WALLET_SIGNATURE_WINDOW_SECONDS {
		return fiber.NewError(fiber.StatusUnauthorized, "Your phone's clock is too far off. Check its date and time.")
	}
	sig := strings.ToLower(strings.TrimSpace(c.Get("X-MW-Sig")))
	if err := hubsig.Verify(key, sig, hubsig.Message(action, acc.ID, ts, c.Body())); err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "The signature doesn't match. Nothing was sent.")
	}
	fresh, err := models.UseSignature(sig, dev.ID, now)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	if !fresh {
		return fiber.NewError(fiber.StatusUnauthorized, "That approval was already used. Nothing was sent.")
	}
	return nil
}

func ledgerEnabled() bool { return os.Getenv("MATHS_WALLETS_LEDGER") == "on" }

// ledgerCapFor is the most an account may hold: puzzle wallets hold less.
func ledgerCapFor(acc models.MathsLedgerAccount) int64 {
	if strings.HasPrefix(acc.Kind, "PUZZLE:") {
		return constants.MATHS_WALLET_PUZZLE_CAP_SATS
	}
	return ledgerCapSats()
}

func ledgerCapSats() int64 {
	if v, err := strconv.ParseInt(os.Getenv("MATHS_WALLET_LEDGER_CAP_SATS"), 10, 64); err == nil && v > 0 {
		return v
	}
	return constants.MATHS_WALLET_DEFAULT_LEDGER_CAP_SATS
}

// ledgerAccount checks the switch and the kind, and returns the caller's account.
func ledgerAccount(c *fiber.Ctx, action string) (models.MathsLedgerAccount, error) {
	acc, err := resolveLedgerAccount(c, action)
	if err == nil && acc.ID != "" {
		if userID, _ := c.Locals("userID").(string); userID != "" {
			kind := acc.Kind
			if err := models.RecordWalletOpen(userID, kind); err != nil {
				log.Printf("Maths wallets: couldn't record open of %s: %v", kind, err)
			}
		}
	}
	return acc, err
}

func resolveLedgerAccount(c *fiber.Ctx, action string) (models.MathsLedgerAccount, error) {
	if !ledgerEnabled() {
		return models.MathsLedgerAccount{}, fiber.NewError(fiber.StatusNotFound, "Lightning Maths Wallets aren't open yet.")
	}
	userID, _ := c.Locals("userID").(string)
	if userID == "" {
		return models.MathsLedgerAccount{}, fiber.NewError(fiber.StatusUnauthorized, "Please sign in.")
	}
	if slug, ok := strings.CutPrefix(strings.ToLower(c.Params("kind")), puzzleKindPrefix); ok {
		w, err := puzzleWalletType(slug)
		if err != nil {
			return models.MathsLedgerAccount{}, err
		}
		acc, err := models.GetOrCreateLedgerAccount(userID, models.PuzzleLedgerKind(w.ID))
		if err != nil {
			return acc, fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}
		return acc, nil
	}
	kind := strings.ToUpper(c.Params("kind"))
	if !ledgerKinds[kind] {
		return models.MathsLedgerAccount{}, fiber.NewError(fiber.StatusNotFound, "No such wallet.")
	}
	owner := userID
	if pqKinds[kind] {
		// Only reachable through LedgerPQ, which checked the signature.
		pq, _ := c.Locals("pqOwner").(string)
		if pq == "" {
			return models.MathsLedgerAccount{}, fiber.NewError(fiber.StatusUnauthorized, "Open the wallet with its words first.")
		}
		owner = pq
	} else if keyKinds[kind] {
		key, err := checkKeySignature(c, action)
		if err != nil {
			return models.MathsLedgerAccount{}, err
		}
		owner = seedOwner(key)
	}
	acc, err := models.GetOrCreateLedgerAccount(owner, kind)
	if err != nil {
		return acc, fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return acc, nil
}

// keyKinds are wallets owned by a key, not by a BHS account: whoever has the
// seed words (and is signed in to BHS) opens the same balance.
var keyKinds = map[string]bool{"SEED": true}

// moneyActions can be approved only once; reads may repeat (e.g. polling).
var moneyActions = map[string]bool{"send": true, "transfer": true}

func seedOwner(publicKey string) string { return "key:" + publicKey }

// checkKeySignature verifies a seed wallet's request: signed by the key the
// words make, for this action and body, recently. The message's account part
// is the public key itself, since the key IS the wallet.
func checkKeySignature(c *fiber.Ctx, action string) (string, error) {
	key, err := hubsig.NormaliseKey(c.Get("X-MW-Key"))
	if err != nil {
		return "", fiber.NewError(fiber.StatusUnauthorized, "Open the wallet with its words first.")
	}
	now := timeNow()
	ts, err := strconv.ParseInt(c.Get("X-MW-Time"), 10, 64)
	if err != nil {
		return "", fiber.NewError(fiber.StatusUnauthorized, "Missing signature time.")
	}
	if d := now.Unix() - ts; d > constants.MATHS_WALLET_SIGNATURE_WINDOW_SECONDS || d < -constants.MATHS_WALLET_SIGNATURE_WINDOW_SECONDS {
		return "", fiber.NewError(fiber.StatusUnauthorized, "Your device's clock is too far off. Check its date and time.")
	}
	sig := strings.ToLower(strings.TrimSpace(c.Get("X-MW-Sig")))
	if err := hubsig.Verify(key, sig, hubsig.Message(action, key, ts, c.Body())); err != nil {
		return "", fiber.NewError(fiber.StatusUnauthorized, "The signature doesn't match. Nothing was done.")
	}
	if moneyActions[action] {
		fresh, err := models.UseSignature(sig, "", now)
		if err != nil {
			return "", fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}
		if !fresh {
			return "", fiber.NewError(fiber.StatusUnauthorized, "That approval was already used. Nothing was sent.")
		}
	}
	return key, nil
}

func ledgerError(err error) error {
	switch {
	case errors.Is(err, models.ErrLedgerInsufficient), errors.Is(err, models.ErrLedgerOverCap),
		errors.Is(err, models.ErrLedgerSameAccount), errors.Is(err, models.ErrLedgerBadAmount):
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	case errors.Is(err, models.ErrLedgerFrozen):
		return fiber.NewError(fiber.StatusForbidden, err.Error())
	}
	return fiber.NewError(fiber.StatusInternalServerError, err.Error())
}

func accountView(acc models.MathsLedgerAccount) (fiber.Map, error) {
	entries, err := models.RecentLedgerEntries(acc.ID, 20)
	if err != nil {
		return nil, err
	}
	if entries == nil {
		entries = []models.MathsLedgerEntry{}
	}
	devices, err := models.ActiveDevices(acc.ID)
	if err != nil {
		return nil, err
	}
	if devices == nil {
		devices = []models.MathsWalletDevice{}
	}
	return fiber.Map{"account": acc, "capSats": ledgerCapFor(acc), "entries": entries,
		"needsSignature": signedKinds[acc.Kind], "devices": devices}, nil
}

// GetLedgerAccount shows the caller's balance and recent movements.
// GET /api/v1/mathswallet/ledger/:kind
var GetLedgerAccount = func(c *fiber.Ctx) error {
	acc, err := ledgerAccount(c, "view")
	if err != nil {
		return err
	}
	view, err := accountView(acc)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"status": "success", "data": view})
}

// CreateLedgerInvoice makes a Lightning invoice that deposits into the wallet.
// POST /api/v1/mathswallet/ledger/:kind/receive  {amountSats}
var CreateLedgerInvoice = func(c *fiber.Ctx) error {
	acc, err := ledgerAccount(c, "receive")
	if err != nil {
		return err
	}
	if acc.Status != models.LedgerStatusActive {
		return ledgerError(models.ErrLedgerFrozen)
	}
	var body struct {
		AmountSats int64 `json:"amountSats"`
	}
	if err := c.BodyParser(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body!")
	}
	capSats := ledgerCapFor(acc)
	if body.AmountSats < 1 || body.AmountSats > capSats {
		return fiber.NewError(fiber.StatusBadRequest, "Choose an amount from 1 to "+strconv.FormatInt(capSats, 10)+" sats.")
	}

	now := timeNow()
	open, err := models.CountPendingInvoices(acc.ID, now)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	if open >= constants.MATHS_WALLET_MAX_PENDING_INVOICES {
		return fiber.NewError(fiber.StatusTooManyRequests, "You have too many unpaid invoices. Wait for them to expire.")
	}
	pending, err := models.PendingInvoiceSats(acc.ID, now)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	if acc.BalanceSats+pending+body.AmountSats > capSats {
		return ledgerError(models.ErrLedgerOverCap)
	}

	walletID := os.Getenv("BLINK_WALLET_ID")
	if walletID == "" {
		return fiber.NewError(fiber.StatusServiceUnavailable, "Deposits aren't set up yet.")
	}
	inv, err := newLedgerBlink().CreateInvoiceOnBehalfOfRecipient(walletID, body.AmountSats,
		"BitcoinHighSchool.com Maths Wallet deposit", constants.MATHS_WALLET_INVOICE_MINUTES)
	if err != nil {
		return fiber.NewError(fiber.StatusBadGateway, "Couldn't create the Lightning invoice: "+err.Error())
	}
	saved, err := models.CreateLedgerInvoice(models.MathsLedgerInvoice{
		AccountID: acc.ID, AmountSats: body.AmountSats,
		PaymentRequest: inv.PaymentRequest, PaymentHash: inv.PaymentHash,
		ExpiresAt: now.Add(constants.MATHS_WALLET_INVOICE_MINUTES * time.Minute),
	})
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"status": "success", "data": saved})
}

// GetLedgerInvoice asks Blink whether a deposit was paid, and credits it once.
// GET /api/v1/mathswallet/ledger/:kind/invoices/:id
var GetLedgerInvoice = func(c *fiber.Ctx) error {
	acc, err := ledgerAccount(c, "invoice")
	if err != nil {
		return err
	}
	invoiceID := c.Params("id")
	if invoiceID == "" {
		invoiceID, _ = c.Locals("invoiceID").(string)
	}
	inv, err := models.FindLedgerInvoice(acc.ID, invoiceID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	if inv.ID == "" {
		return fiber.NewError(fiber.StatusNotFound, "Invoice not found.")
	}

	if inv.Status == models.LedgerInvoicePending {
		status, err := newLedgerBlink().GetInvoicePaymentStatus(inv.PaymentRequest)
		if err != nil {
			log.Printf("Maths ledger invoice %s: status check failed: %v", inv.ID, err)
			// Never expire on our clock alone: a payment may have landed.
			status = models.LedgerInvoicePending
		}
		switch status {
		case models.LedgerInvoicePaid:
			if credited, err := models.CreditPaidInvoice(inv.ID); err != nil {
				return fiber.NewError(fiber.StatusInternalServerError, err.Error())
			} else if credited {
				log.Printf("Maths ledger: invoice %s PAID, %d sats credited to %s", inv.ID, inv.AmountSats, acc.ID)
			}
		case models.LedgerInvoiceExpired:
			if err := models.MarkLedgerInvoiceExpired(inv.ID); err != nil {
				return fiber.NewError(fiber.StatusInternalServerError, err.Error())
			}
		}
		inv, _ = models.FindLedgerInvoice(acc.ID, inv.ID)
		acc, _ = models.FindLedgerAccount(acc.ID)
	}
	return c.JSON(fiber.Map{"status": "success", "data": fiber.Map{"invoice": inv, "balanceSats": acc.BalanceSats}})
}

// coverage checks that BiTE's Blink wallet holds at least what users are owed.
func coverage(blink ledgerBlink) (models.LedgerTotals, int64, error) {
	totals, err := models.GetLedgerTotals()
	if err != nil {
		return totals, 0, err
	}
	balance, err := blink.GetWalletBalance(os.Getenv("BLINK_WALLET_ID"))
	return totals, balance, err
}

// SendLedgerToBlink pays sats from the wallet to a Blink Lightning address.
// POST /api/v1/mathswallet/ledger/:kind/send  {address, amountSats}
var SendLedgerToBlink = func(c *fiber.Ctx) error {
	acc, err := ledgerAccount(c, "send")
	if err != nil {
		return err
	}
	var body struct {
		Address    string `json:"address"`
		AmountSats int64  `json:"amountSats"`
	}
	if err := c.BodyParser(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body!")
	}
	if err := requireSignature(c, acc, "send"); err != nil {
		return err
	}
	if err := requirePuzzleKey(c, acc); err != nil {
		return err
	}
	address := strings.ToLower(strings.TrimSpace(body.Address))
	if !strings.HasSuffix(address, "@blink.sv") || len(address) > 80 || strings.Count(address, "@") != 1 {
		return fiber.NewError(fiber.StatusBadRequest, "For now you can only send to a Blink address (name@blink.sv).")
	}
	if body.AmountSats < 1 {
		return ledgerError(models.ErrLedgerBadAmount)
	}
	if body.AmountSats > acc.BalanceSats {
		return ledgerError(models.ErrLedgerInsufficient)
	}

	walletID := os.Getenv("BLINK_WALLET_ID")
	blink := newLedgerBlink()
	info, err := blink.CheckLightningAddressAvailability(address)
	if err != nil {
		return fiber.NewError(fiber.StatusBadGateway, "Couldn't reach Blink: "+err.Error())
	}
	if info == nil || info.WalletID == "" {
		return fiber.NewError(fiber.StatusBadRequest, "That Blink address wasn't found.")
	}
	if info.WalletID == walletID {
		return fiber.NewError(fiber.StatusBadRequest, "That's BitcoinHighSchool.com's own wallet. Send to your own Blink address.")
	}

	totals, blinkBalance, err := coverage(blink)
	if err != nil {
		log.Printf("Maths ledger: coverage check failed: %v", err)
		return fiber.NewError(fiber.StatusServiceUnavailable, "Sending is paused for a moment. Try again soon.")
	}
	if blinkBalance < totals.MustCoverSats() {
		log.Printf("Maths ledger: SENDS PAUSED. Blink holds %d sats but users are owed %d (%s)",
			blinkBalance, totals.MustCoverSats(), totals)
		return fiber.NewError(fiber.StatusServiceUnavailable, "Sending is paused while we check balances. Your sats are safe.")
	}

	entry, err := models.BeginLedgerSend(acc.ID, body.AmountSats, address)
	if err != nil {
		return ledgerError(err)
	}
	res, err := blink.PayLightningAddress(walletID, address, body.AmountSats, "From your BitcoinHighSchool.com Maths Wallet")
	switch {
	case err != nil:
		// We don't know whether it went through: leave it PENDING for the admin.
		log.Printf("Maths ledger send %s: Blink request failed, left PENDING: %v", entry.ID, err)
		return c.Status(fiber.StatusAccepted).JSON(fiber.Map{"status": "pending",
			"message": "We're checking this payment with Blink.", "data": entry})
	case res.Paid():
		ref := ""
		if res.Transaction != nil {
			ref = res.Transaction.ID
		}
		if err := models.SettleLedgerSend(entry.ID, ref); err != nil {
			log.Printf("Maths ledger send %s: paid but not saved as settled: %v", entry.ID, err)
		}
		entry.Status = models.LedgerEntrySettled
		return c.JSON(fiber.Map{"status": "success", "data": entry})
	case res.Pending():
		return c.Status(fiber.StatusAccepted).JSON(fiber.Map{"status": "pending",
			"message": "Blink is still settling this payment.", "data": entry})
	default:
		msg := res.ErrorMessage
		if msg == "" {
			msg = "Blink status " + res.Status
		}
		if err := models.FailLedgerSend(entry.ID, msg); err != nil {
			log.Printf("Maths ledger send %s: FAILED but sats NOT returned: %v", entry.ID, err)
			return fiber.NewError(fiber.StatusInternalServerError, "Payment failed. Contact support.")
		}
		return fiber.NewError(fiber.StatusBadGateway, "Payment failed, your sats are back: "+msg)
	}
}

// TransferLedger sends sats to another Maths Wallet on BHS (instant, free).
// POST /api/v1/mathswallet/ledger/:kind/transfer  {toAccountID, amountSats}
var TransferLedger = func(c *fiber.Ctx) error {
	acc, err := ledgerAccount(c, "transfer")
	if err != nil {
		return err
	}
	var body struct {
		ToAccountID string `json:"toAccountID"`
		AmountSats  int64  `json:"amountSats"`
	}
	if err := c.BodyParser(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body!")
	}
	if err := requireSignature(c, acc, "transfer"); err != nil {
		return err
	}
	if err := requirePuzzleKey(c, acc); err != nil {
		return err
	}
	to, err := models.FindLedgerAccount(strings.TrimSpace(body.ToAccountID))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	if to.ID == "" {
		return fiber.NewError(fiber.StatusBadRequest, "No Maths Wallet with that ID.")
	}
	if err := models.TransferLedger(acc.ID, to.ID, body.AmountSats, ledgerCapFor(to)); err != nil {
		return ledgerError(err)
	}
	acc, _ = models.FindLedgerAccount(acc.ID)
	view, err := accountView(acc)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"status": "success", "data": view})
}

// AdminLedgerSummary compares what users are owed with BiTE's Blink balance.
// GET /api/v1/mathswallet/admin/ledger
var AdminLedgerSummary = func(c *fiber.Ctx) error {
	totals, blinkBalance, err := coverage(newLedgerBlink())
	blinkErr := ""
	if err != nil {
		blinkErr = err.Error()
	}
	pending, perr := models.PendingLedgerSends(50)
	if perr != nil {
		return fiber.NewError(fiber.StatusInternalServerError, perr.Error())
	}
	if pending == nil {
		pending = []models.MathsLedgerEntry{}
	}
	return c.JSON(fiber.Map{"status": "success", "data": fiber.Map{
		"enabled":          ledgerEnabled(),
		"totals":           totals,
		"mustCoverSats":    totals.MustCoverSats(),
		"blinkBalanceSats": blinkBalance,
		"blinkError":       blinkErr,
		"covered":          err == nil && blinkBalance >= totals.MustCoverSats(),
		"pendingSends":     pending,
	}})
}

// RegisterLedgerDevice links this phone's public key to the caller's wallet.
// POST /api/v1/mathswallet/ledger/:kind/devices  {publicKey, label}
var RegisterLedgerDevice = func(c *fiber.Ctx) error {
	acc, err := ledgerAccount(c, "device")
	if err != nil {
		return err
	}
	if !signedKinds[acc.Kind] {
		return fiber.NewError(fiber.StatusBadRequest, "This wallet doesn't use phone keys.")
	}
	var body struct {
		PublicKey string `json:"publicKey"`
		Label     string `json:"label"`
	}
	if err := c.BodyParser(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body!")
	}
	key, err := hubsig.NormaliseKey(body.PublicKey)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "That isn't a valid public key.")
	}
	label := strings.TrimSpace(body.Label)
	if len(label) > 60 {
		label = label[:60]
	}
	dev, err := models.RegisterDevice(acc.ID, key, label, constants.MATHS_WALLET_MAX_DEVICES, newDeviceDelay(), timeNow())
	switch {
	case errors.Is(err, models.ErrDeviceLimit), errors.Is(err, models.ErrDeviceTaken):
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	case err != nil:
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"status": "success", "data": dev})
}

// RevokeLedgerDevice unlinks a phone (for a lost or replaced phone).
// DELETE /api/v1/mathswallet/ledger/:kind/devices/:id
var RevokeLedgerDevice = func(c *fiber.Ctx) error {
	acc, err := ledgerAccount(c, "device")
	if err != nil {
		return err
	}
	ok, err := models.RevokeDevice(acc.ID, c.Params("id"), timeNow())
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	if !ok {
		return fiber.NewError(fiber.StatusNotFound, "Phone not found.")
	}
	return c.JSON(fiber.Map{"status": "success"})
}
