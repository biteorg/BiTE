package models

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Maths Wallets ledger: each user's sats in a Lightning Maths Wallet are a
// balance on BitcoinHighSchool.com, backed by BiTE's Blink wallet (the
// LndHub model: one node, many accounts, balances in our own database).
//
// Every change to a balance happens inside a transaction that locks the
// account row, and writes a ledger entry next to it.

const (
	LedgerStatusActive = "ACTIVE"
	LedgerStatusFrozen = "FROZEN"

	LedgerEntryReceive     = "RECEIVE"
	LedgerEntrySend        = "SEND"
	LedgerEntryTransferIn  = "TRANSFER_IN"
	LedgerEntryTransferOut = "TRANSFER_OUT"
	LedgerEntryReversal    = "REVERSAL"
	LedgerEntryGift        = "GIFT"

	LedgerEntryPending = "PENDING"
	LedgerEntrySettled = "SETTLED"
	LedgerEntryFailed  = "FAILED"

	LedgerInvoicePending = "PENDING"
	LedgerInvoicePaid    = "PAID"
	LedgerInvoiceExpired = "EXPIRED"
)

var (
	ErrLedgerInsufficient = errors.New("not enough sats in this wallet")
	ErrLedgerFrozen       = errors.New("this wallet is frozen")
	ErrLedgerOverCap      = errors.New("that would take the wallet over its balance limit")
	ErrLedgerSameAccount  = errors.New("can't send a wallet's sats to itself")
	ErrLedgerBadAmount    = errors.New("amount must be at least 1 sat")
)

// MathsLedgerAccount is one user's balance in one kind of Maths Wallet.
type MathsLedgerAccount struct {
	ID          string    `gorm:"column:id;type:uuid;primaryKey" json:"id"`
	UserID      string    `gorm:"column:userID;not null;uniqueIndex:idx_mla_user_kind" json:"userID"`
	Kind        string    `gorm:"column:kind;not null;uniqueIndex:idx_mla_user_kind" json:"kind"` // HUB, ...
	BalanceSats int64     `gorm:"column:balanceSats;not null;default:0;check:chk_mla_balance_nonneg,\"balanceSats\" >= 0" json:"balanceSats"`
	Status      string    `gorm:"column:status;not null;default:'ACTIVE'" json:"status"`
	CreatedAt   time.Time `gorm:"column:createdAt" json:"createdAt"`
	UpdatedAt   time.Time `gorm:"column:updatedAt" json:"updatedAt"`
}

// MathsLedgerEntry is one movement of sats. AmountSats is signed: + in, - out.
type MathsLedgerEntry struct {
	ID           string    `gorm:"column:id;type:uuid;primaryKey" json:"id"`
	AccountID    string    `gorm:"column:accountID;not null;index" json:"accountID"`
	Kind         string    `gorm:"column:kind;not null" json:"kind"`
	AmountSats   int64     `gorm:"column:amountSats;not null" json:"amountSats"`
	Status       string    `gorm:"column:status;not null;index" json:"status"`
	Counterparty string    `gorm:"column:counterparty;default:''" json:"counterparty"`
	Reference    string    `gorm:"column:reference;default:'';index" json:"reference"`
	Info         string    `gorm:"column:info;type:text;default:''" json:"info"`
	CreatedAt    time.Time `gorm:"column:createdAt;index" json:"createdAt"`
	UpdatedAt    time.Time `gorm:"column:updatedAt" json:"updatedAt"`
}

// MathsLedgerInvoice is a Blink invoice that pays sats into an account.
type MathsLedgerInvoice struct {
	ID             string    `gorm:"column:id;type:uuid;primaryKey" json:"id"`
	AccountID      string    `gorm:"column:accountID;not null;index" json:"accountID"`
	AmountSats     int64     `gorm:"column:amountSats;not null" json:"amountSats"`
	PaymentRequest string    `gorm:"column:paymentRequest;type:text;not null;uniqueIndex" json:"paymentRequest"`
	PaymentHash    string    `gorm:"column:paymentHash;default:''" json:"paymentHash"`
	Status         string    `gorm:"column:status;not null;default:'PENDING';index" json:"status"`
	ExpiresAt      time.Time `gorm:"column:expiresAt;not null" json:"expiresAt"`
	CreatedAt      time.Time `gorm:"column:createdAt" json:"createdAt"`
	UpdatedAt      time.Time `gorm:"column:updatedAt" json:"updatedAt"`
}

func (a *MathsLedgerAccount) BeforeCreate(tx *gorm.DB) error {
	tx.Statement.SetColumn("ID", uuid.New().String())
	return nil
}

func (e *MathsLedgerEntry) BeforeCreate(tx *gorm.DB) error {
	tx.Statement.SetColumn("ID", uuid.New().String())
	return nil
}

func (i *MathsLedgerInvoice) BeforeCreate(tx *gorm.DB) error {
	tx.Statement.SetColumn("ID", uuid.New().String())
	return nil
}

func lockAccount(tx *gorm.DB, id string) (MathsLedgerAccount, error) {
	var acc MathsLedgerAccount
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).First(&acc).Error
	return acc, err
}

func addToBalance(tx *gorm.DB, id string, delta int64) error {
	return tx.Model(&MathsLedgerAccount{}).Where("id = ?", id).
		Updates(map[string]interface{}{
			"balanceSats": gorm.Expr(`"balanceSats" + ?`, delta),
			"updatedAt":   time.Now(),
		}).Error
}

// GetOrCreateLedgerAccount returns the user's account of this kind, making it
// the first time. Safe when two requests race (unique index + DO NOTHING).
func GetOrCreateLedgerAccount(userID, kind string) (MathsLedgerAccount, error) {
	acc := MathsLedgerAccount{UserID: userID, Kind: kind, Status: LedgerStatusActive}
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&acc).Error; err != nil {
		return MathsLedgerAccount{}, err
	}
	var found MathsLedgerAccount
	err := db.Where(`"userID" = ? AND kind = ?`, userID, kind).First(&found).Error
	return found, err
}

// FindLedgerAccount returns the account, or one with empty ID if none exists.
func FindLedgerAccount(id string) (MathsLedgerAccount, error) {
	if _, err := uuid.Parse(id); err != nil {
		return MathsLedgerAccount{}, nil
	}
	var acc MathsLedgerAccount
	err := db.Where("id = ?", id).First(&acc).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return MathsLedgerAccount{}, nil
	}
	return acc, err
}

// RecentLedgerEntries lists an account's latest movements, newest first.
func RecentLedgerEntries(accountID string, limit int) ([]MathsLedgerEntry, error) {
	var entries []MathsLedgerEntry
	err := db.Where(`"accountID" = ?`, accountID).Order(`"createdAt" DESC`).Limit(limit).Find(&entries).Error
	return entries, err
}

// PendingInvoiceSats is the total of unpaid, unexpired invoices for an account.
func PendingInvoiceSats(accountID string, now time.Time) (int64, error) {
	var total int64
	err := db.Model(&MathsLedgerInvoice{}).
		Where(`"accountID" = ? AND status = ? AND "expiresAt" > ?`, accountID, LedgerInvoicePending, now).
		Select(`COALESCE(SUM("amountSats"), 0)`).Scan(&total).Error
	return total, err
}

func CreateLedgerInvoice(inv MathsLedgerInvoice) (MathsLedgerInvoice, error) {
	inv.Status = LedgerInvoicePending
	err := db.Create(&inv).Error
	return inv, err
}

// FindLedgerInvoice returns the invoice if it belongs to the account.
func FindLedgerInvoice(accountID, invoiceID string) (MathsLedgerInvoice, error) {
	if _, err := uuid.Parse(invoiceID); err != nil {
		return MathsLedgerInvoice{}, nil
	}
	var inv MathsLedgerInvoice
	err := db.Where(`id = ? AND "accountID" = ?`, invoiceID, accountID).First(&inv).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return MathsLedgerInvoice{}, nil
	}
	return inv, err
}

// CreditPaidInvoice marks a PENDING invoice PAID and credits its account,
// exactly once however many times it is called.
func CreditPaidInvoice(invoiceID string) (bool, error) {
	credited := false
	err := db.Transaction(func(tx *gorm.DB) error {
		var inv MathsLedgerInvoice
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", invoiceID).First(&inv).Error; err != nil {
			return err
		}
		if inv.Status == LedgerInvoicePaid {
			return nil
		}
		if _, err := lockAccount(tx, inv.AccountID); err != nil {
			return err
		}
		if err := tx.Model(&MathsLedgerInvoice{}).Where("id = ?", inv.ID).
			Updates(map[string]interface{}{"status": LedgerInvoicePaid, "updatedAt": time.Now()}).Error; err != nil {
			return err
		}
		if err := addToBalance(tx, inv.AccountID, inv.AmountSats); err != nil {
			return err
		}
		if err := tx.Create(&MathsLedgerEntry{
			AccountID: inv.AccountID, Kind: LedgerEntryReceive, AmountSats: inv.AmountSats,
			Status: LedgerEntrySettled, Counterparty: "Lightning invoice", Reference: inv.PaymentHash,
		}).Error; err != nil {
			return err
		}
		credited = true
		return nil
	})
	return credited, err
}

// MarkLedgerInvoiceExpired flips a PENDING invoice to EXPIRED (never a PAID one).
func MarkLedgerInvoiceExpired(invoiceID string) error {
	return db.Model(&MathsLedgerInvoice{}).
		Where("id = ? AND status = ?", invoiceID, LedgerInvoicePending).
		Updates(map[string]interface{}{"status": LedgerInvoiceExpired, "updatedAt": time.Now()}).Error
}

// BeginLedgerSend takes the sats out of the account before Blink is asked to
// pay, and records a PENDING send. Call SettleLedgerSend or FailLedgerSend
// with Blink's answer.
func BeginLedgerSend(accountID string, amountSats int64, counterparty string) (MathsLedgerEntry, error) {
	if amountSats < 1 {
		return MathsLedgerEntry{}, ErrLedgerBadAmount
	}
	var entry MathsLedgerEntry
	err := db.Transaction(func(tx *gorm.DB) error {
		acc, err := lockAccount(tx, accountID)
		if err != nil {
			return err
		}
		if acc.Status != LedgerStatusActive {
			return ErrLedgerFrozen
		}
		if acc.BalanceSats < amountSats {
			return ErrLedgerInsufficient
		}
		if err := addToBalance(tx, accountID, -amountSats); err != nil {
			return err
		}
		entry = MathsLedgerEntry{
			AccountID: accountID, Kind: LedgerEntrySend, AmountSats: -amountSats,
			Status: LedgerEntryPending, Counterparty: counterparty,
		}
		return tx.Create(&entry).Error
	})
	return entry, err
}

// SettleLedgerSend records that Blink paid a pending send.
func SettleLedgerSend(entryID, reference string) error {
	return db.Model(&MathsLedgerEntry{}).
		Where("id = ? AND status = ?", entryID, LedgerEntryPending).
		Updates(map[string]interface{}{"status": LedgerEntrySettled, "reference": reference, "updatedAt": time.Now()}).Error
}

// FailLedgerSend records that Blink refused a pending send and gives the sats
// back, exactly once.
func FailLedgerSend(entryID, info string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		var entry MathsLedgerEntry
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", entryID).First(&entry).Error; err != nil {
			return err
		}
		if entry.Status != LedgerEntryPending || entry.Kind != LedgerEntrySend {
			return nil
		}
		if _, err := lockAccount(tx, entry.AccountID); err != nil {
			return err
		}
		if err := tx.Model(&MathsLedgerEntry{}).Where("id = ?", entry.ID).
			Updates(map[string]interface{}{"status": LedgerEntryFailed, "info": info, "updatedAt": time.Now()}).Error; err != nil {
			return err
		}
		if err := addToBalance(tx, entry.AccountID, -entry.AmountSats); err != nil {
			return err
		}
		return tx.Create(&MathsLedgerEntry{
			AccountID: entry.AccountID, Kind: LedgerEntryReversal, AmountSats: -entry.AmountSats,
			Status: LedgerEntrySettled, Counterparty: entry.Counterparty, Reference: entry.ID,
			Info: "Payment failed, sats returned",
		}).Error
	})
}

// TransferLedger moves sats between two Maths Wallet accounts inside BHS.
// capSats limits the receiving balance (0 = no limit).
func TransferLedger(fromID, toID string, amountSats, capSats int64) error {
	if amountSats < 1 {
		return ErrLedgerBadAmount
	}
	if fromID == toID {
		return ErrLedgerSameAccount
	}
	ref := uuid.New().String()
	return db.Transaction(func(tx *gorm.DB) error {
		// Lock in a fixed order so two opposite transfers can't deadlock.
		first, second := fromID, toID
		if second < first {
			first, second = second, first
		}
		a, err := lockAccount(tx, first)
		if err != nil {
			return err
		}
		b, err := lockAccount(tx, second)
		if err != nil {
			return err
		}
		from, to := a, b
		if from.ID != fromID {
			from, to = b, a
		}
		if from.Status != LedgerStatusActive || to.Status != LedgerStatusActive {
			return ErrLedgerFrozen
		}
		if from.BalanceSats < amountSats {
			return ErrLedgerInsufficient
		}
		if capSats > 0 && to.BalanceSats+amountSats > capSats {
			return ErrLedgerOverCap
		}
		if err := addToBalance(tx, from.ID, -amountSats); err != nil {
			return err
		}
		if err := addToBalance(tx, to.ID, amountSats); err != nil {
			return err
		}
		if err := tx.Create(&MathsLedgerEntry{AccountID: from.ID, Kind: LedgerEntryTransferOut, AmountSats: -amountSats,
			Status: LedgerEntrySettled, Counterparty: "Maths Wallet " + to.ID, Reference: ref}).Error; err != nil {
			return err
		}
		return tx.Create(&MathsLedgerEntry{AccountID: to.ID, Kind: LedgerEntryTransferIn, AmountSats: amountSats,
			Status: LedgerEntrySettled, Counterparty: "Maths Wallet " + from.ID, Reference: ref}).Error
	})
}

// LedgerTotals is what BiTE's Blink wallet must cover.
type LedgerTotals struct {
	Accounts         int64 `json:"accounts"`
	BalanceSats      int64 `json:"balanceSats"`      // owed to users now
	PendingSendSats  int64 `json:"pendingSendSats"`  // taken from balances, not yet confirmed paid by Blink
	PendingSendCount int64 `json:"pendingSendCount"` // (still in BiTE's Blink wallet until confirmed)
}

// MustCoverSats is the least BiTE's Blink wallet must hold for users.
func (t LedgerTotals) MustCoverSats() int64 { return t.BalanceSats + t.PendingSendSats }

func GetLedgerTotals() (LedgerTotals, error) {
	var t LedgerTotals
	var a struct {
		Accounts int64 `gorm:"column:accounts"`
		Sats     int64 `gorm:"column:sats"`
	}
	if err := db.Model(&MathsLedgerAccount{}).
		Select(`COUNT(*) AS accounts, COALESCE(SUM("balanceSats"), 0) AS sats`).
		Scan(&a).Error; err != nil {
		return t, err
	}
	t.Accounts, t.BalanceSats = a.Accounts, a.Sats
	var p struct {
		Sats  int64 `gorm:"column:sats"`
		Count int64 `gorm:"column:count"`
	}
	if err := db.Model(&MathsLedgerEntry{}).
		Where("kind = ? AND status = ?", LedgerEntrySend, LedgerEntryPending).
		Select(`COALESCE(SUM(-"amountSats"), 0) AS sats, COUNT(*) AS count`).Scan(&p).Error; err != nil {
		return t, err
	}
	t.PendingSendSats, t.PendingSendCount = p.Sats, p.Count
	return t, nil
}

// PendingLedgerSends lists sends Blink hasn't confirmed, oldest first, for the admin.
func PendingLedgerSends(limit int) ([]MathsLedgerEntry, error) {
	var entries []MathsLedgerEntry
	err := db.Where("kind = ? AND status = ?", LedgerEntrySend, LedgerEntryPending).
		Order(`"createdAt" ASC`).Limit(limit).Find(&entries).Error
	return entries, err
}

func (t LedgerTotals) String() string {
	return fmt.Sprintf("%d accounts, %d sats owed, %d sats in %d pending sends",
		t.Accounts, t.BalanceSats, t.PendingSendSats, t.PendingSendCount)
}

// CountPendingInvoices counts unpaid, unexpired invoices for an account.
func CountPendingInvoices(accountID string, now time.Time) (int64, error) {
	var n int64
	err := db.Model(&MathsLedgerInvoice{}).
		Where(`"accountID" = ? AND status = ? AND "expiresAt" > ?`, accountID, LedgerInvoicePending, now).
		Count(&n).Error
	return n, err
}

var (
	ErrDeviceLimit = errors.New("this wallet already has the most phones allowed; remove one first")
	ErrDeviceTaken = errors.New("that key belongs to another wallet")
)

// MathsWalletDevice is a phone (or browser) whose key may approve sends from
// a Hub wallet. The private key never leaves the device; only the x-only
// public key is stored.
type MathsWalletDevice struct {
	ID         string     `gorm:"column:id;type:uuid;primaryKey" json:"id"`
	AccountID  string     `gorm:"column:accountID;not null;index" json:"accountID"`
	PublicKey  string     `gorm:"column:publicKey;not null;uniqueIndex" json:"publicKey"`
	Label      string     `gorm:"column:label;default:''" json:"label"`
	CanSendAt  time.Time  `gorm:"column:canSendAt;not null" json:"canSendAt"`
	LastUsedAt *time.Time `gorm:"column:lastUsedAt" json:"lastUsedAt"`
	RevokedAt  *time.Time `gorm:"column:revokedAt" json:"revokedAt"`
	CreatedAt  time.Time  `gorm:"column:createdAt" json:"createdAt"`
}

// MathsWalletUsedSignature stops a signature being replayed.
type MathsWalletUsedSignature struct {
	Signature string    `gorm:"column:signature;primaryKey" json:"-"`
	CreatedAt time.Time `gorm:"column:createdAt;index" json:"-"`
}

func (d *MathsWalletDevice) BeforeCreate(tx *gorm.DB) error {
	tx.Statement.SetColumn("ID", uuid.New().String())
	return nil
}

// ActiveDevices lists an account's devices that haven't been removed.
func ActiveDevices(accountID string) ([]MathsWalletDevice, error) {
	var ds []MathsWalletDevice
	err := db.Where(`"accountID" = ? AND "revokedAt" IS NULL`, accountID).Order(`"createdAt" ASC`).Find(&ds).Error
	return ds, err
}

// RegisterDevice adds a device key to an account. The first device can send
// at once; later ones wait `delay`, so a stolen BHS password alone can't
// empty the wallet straight away. Registering the same key again is a no-op.
func RegisterDevice(accountID, publicKey, label string, maxDevices int, delay time.Duration, now time.Time) (MathsWalletDevice, error) {
	var dev MathsWalletDevice
	err := db.Transaction(func(tx *gorm.DB) error {
		if _, err := lockAccount(tx, accountID); err != nil {
			return err
		}
		var existing MathsWalletDevice
		err := tx.Where(`"publicKey" = ?`, publicKey).First(&existing).Error
		if err == nil {
			if existing.AccountID != accountID || existing.RevokedAt != nil {
				return ErrDeviceTaken
			}
			dev = existing
			return nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		var active int64
		if err := tx.Model(&MathsWalletDevice{}).Where(`"accountID" = ? AND "revokedAt" IS NULL`, accountID).Count(&active).Error; err != nil {
			return err
		}
		if int(active) >= maxDevices {
			return ErrDeviceLimit
		}
		var ever int64
		if err := tx.Model(&MathsWalletDevice{}).Where(`"accountID" = ?`, accountID).Count(&ever).Error; err != nil {
			return err
		}
		canSend := now
		if ever > 0 {
			canSend = now.Add(delay)
		}
		dev = MathsWalletDevice{AccountID: accountID, PublicKey: publicKey, Label: label, CanSendAt: canSend}
		return tx.Create(&dev).Error
	})
	return dev, err
}

// RevokeDevice removes a device from an account (it can never come back).
func RevokeDevice(accountID, deviceID string, now time.Time) (bool, error) {
	if _, err := uuid.Parse(deviceID); err != nil {
		return false, nil
	}
	res := db.Model(&MathsWalletDevice{}).
		Where(`id = ? AND "accountID" = ? AND "revokedAt" IS NULL`, deviceID, accountID).
		Update("revokedAt", now)
	return res.RowsAffected == 1, res.Error
}

// FindActiveDevice returns the account's live device with this key, or one with empty ID.
func FindActiveDevice(accountID, publicKey string) (MathsWalletDevice, error) {
	var dev MathsWalletDevice
	err := db.Where(`"accountID" = ? AND "publicKey" = ? AND "revokedAt" IS NULL`, accountID, publicKey).First(&dev).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return MathsWalletDevice{}, nil
	}
	return dev, err
}

// UseSignature records a signature; false means it was already used.
func UseSignature(sig, deviceID string, now time.Time) (bool, error) {
	res := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&MathsWalletUsedSignature{Signature: sig, CreatedAt: now})
	if res.Error != nil {
		return false, res.Error
	}
	if res.RowsAffected == 1 && deviceID != "" {
		db.Model(&MathsWalletDevice{}).Where("id = ?", deviceID).Update("lastUsedAt", now)
	}
	return res.RowsAffected == 1, nil
}
