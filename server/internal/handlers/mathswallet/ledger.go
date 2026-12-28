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
var ledgerKinds = map[string]bool{"HUB": true}

func ledgerEnabled() bool { return os.Getenv("MATHS_WALLETS_LEDGER") == "on" }

func ledgerCapSats() int64 {
	if v, err := strconv.ParseInt(os.Getenv("MATHS_WALLET_LEDGER_CAP_SATS"), 10, 64); err == nil && v > 0 {
		return v
	}
	return constants.MATHS_WALLET_DEFAULT_LEDGER_CAP_SATS
}

// ledgerAccount checks the switch and the kind, and returns the caller's account.
func ledgerAccount(c *fiber.Ctx) (models.MathsLedgerAccount, error) {
	if !ledgerEnabled() {
		return models.MathsLedgerAccount{}, fiber.NewError(fiber.StatusNotFound, "Lightning Maths Wallets aren't open yet.")
	}
	userID, _ := c.Locals("userID").(string)
	if userID == "" {
		return models.MathsLedgerAccount{}, fiber.NewError(fiber.StatusUnauthorized, "Please sign in.")
	}
	kind := strings.ToUpper(c.Params("kind"))
	if !ledgerKinds[kind] {
		return models.MathsLedgerAccount{}, fiber.NewError(fiber.StatusNotFound, "No such wallet.")
	}
	acc, err := models.GetOrCreateLedgerAccount(userID, kind)
	if err != nil {
		return acc, fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return acc, nil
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
	return fiber.Map{"account": acc, "capSats": ledgerCapSats(), "entries": entries}, nil
}

// GetLedgerAccount shows the caller's balance and recent movements.
// GET /api/v1/mathswallet/ledger/:kind
var GetLedgerAccount = func(c *fiber.Ctx) error {
	acc, err := ledgerAccount(c)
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
	acc, err := ledgerAccount(c)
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
	capSats := ledgerCapSats()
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
	acc, err := ledgerAccount(c)
	if err != nil {
		return err
	}
	inv, err := models.FindLedgerInvoice(acc.ID, c.Params("id"))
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
	acc, err := ledgerAccount(c)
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
	acc, err := ledgerAccount(c)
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
	to, err := models.FindLedgerAccount(strings.TrimSpace(body.ToAccountID))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	if to.ID == "" || to.Kind != acc.Kind {
		return fiber.NewError(fiber.StatusBadRequest, "No "+acc.Kind+" Maths Wallet with that ID.")
	}
	if err := models.TransferLedger(acc.ID, to.ID, body.AmountSats, ledgerCapSats()); err != nil {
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
