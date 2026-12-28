package models

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (w *MathsWallet) BeforeCreate(tx *gorm.DB) error {
	tx.Statement.SetColumn("ID", uuid.New().String())
	return nil
}

func (a *MathsWalletAgreement) BeforeCreate(tx *gorm.DB) error {
	tx.Statement.SetColumn("ID", uuid.New().String())
	return nil
}

func (a *MathsWalletAttempt) BeforeCreate(tx *gorm.DB) error {
	tx.Statement.SetColumn("ID", uuid.New().String())
	return nil
}

func (p *MathsWalletPayout) BeforeCreate(tx *gorm.DB) error {
	tx.Statement.SetColumn("ID", uuid.New().String())
	return nil
}

// ---- MathsWallet ----

// FindBySlug returns the wallet, or a wallet with empty ID if none exists.
func (w *MathsWallet) FindBySlug(slug string) (MathsWallet, error) {
	var wallet MathsWallet
	err := db.Where("slug = ?", slug).First(&wallet).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return MathsWallet{}, nil
	}
	return wallet, err
}

func (w *MathsWallet) FindAll() ([]MathsWallet, error) {
	var wallets []MathsWallet
	err := db.Order("level ASC").Order("title ASC").Find(&wallets).Error
	return wallets, err
}

// Save creates the wallet for this slug or fully replaces an existing one
// (a new puzzle: status, crack record and balance are reset by the caller).
func (w *MathsWallet) Save(wallet MathsWallet) (MathsWallet, error) {
	existing, err := w.FindBySlug(wallet.Slug)
	if err != nil {
		return wallet, err
	}
	if existing.ID == "" {
		err = db.Create(&wallet).Error
		return wallet, err
	}
	err = db.Model(&existing).Updates(map[string]interface{}{
		"title":           wallet.Title,
		"level":           wallet.Level,
		"scheme":          wallet.Scheme,
		"network":         wallet.Network,
		"clue":            wallet.Clue,
		"hint":            wallet.Hint,
		"answerHash":      wallet.AnswerHash,
		"balanceSats":     wallet.BalanceSats,
		"status":          wallet.Status,
		"infoSlug":        wallet.InfoSlug,
		"factsSlug":       wallet.FactsSlug,
		"crackedByUserID": gorm.Expr("NULL"),
		"crackedAt":       gorm.Expr("NULL"),
	}).Error
	if err != nil {
		return existing, err
	}
	return w.FindBySlug(wallet.Slug)
}

// TryMarkCracked flips an ACTIVE wallet to CRACKED for this user and empties
// its balance. Only one caller can ever win: the UPDATE only matches while the
// wallet is still ACTIVE. Returns the balance that was in the wallet.
func (w *MathsWallet) TryMarkCracked(walletID, userID string) (bool, int64, error) {
	var balance int64
	won := false
	err := db.Transaction(func(tx *gorm.DB) error {
		var wallet MathsWallet
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", walletID).First(&wallet).Error; err != nil {
			return err
		}
		res := tx.Model(&MathsWallet{}).
			Where("id = ? AND status = ?", walletID, "ACTIVE").
			Updates(map[string]interface{}{
				"status":          "CRACKED",
				"crackedByUserID": userID,
				"crackedAt":       time.Now(),
				"balanceSats":     0,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 1 {
			won = true
			balance = wallet.BalanceSats
		}
		return nil
	})
	return won, balance, err
}

// SetOpenStatus switches a non-cracked wallet between ACTIVE and PAUSED.
func (w *MathsWallet) SetOpenStatus(slug, status string) (bool, error) {
	res := db.Model(&MathsWallet{}).
		Where("slug = ? AND status IN ?", slug, []string{"ACTIVE", "PAUSED", "CRACKED"}).
		Update("status", status)
	return res.RowsAffected == 1, res.Error
}

// ---- Agreements ----

func (a *MathsWalletAgreement) Agree(userID, walletID string) error {
	agreement := MathsWalletAgreement{UserID: userID, MathsWalletID: walletID}
	return db.Where("\"userID\" = ? AND \"mathsWalletID\" = ?", userID, walletID).
		FirstOrCreate(&agreement).Error
}

// AgreedWalletIDs returns the set of wallet IDs this user has agreed to.
func (a *MathsWalletAgreement) AgreedWalletIDs(userID string) (map[string]bool, error) {
	var ids []string
	err := db.Model(&MathsWalletAgreement{}).
		Where("\"userID\" = ?", userID).Pluck("mathsWalletID", &ids).Error
	set := make(map[string]bool, len(ids))
	for _, id := range ids {
		set[id] = true
	}
	return set, err
}

// ---- Attempts ----

func (a *MathsWalletAttempt) Create(attempt MathsWalletAttempt) error {
	return db.Create(&attempt).Error
}

func (a *MathsWalletAttempt) CountSince(userID, walletID string, since time.Time) (int64, error) {
	var count int64
	err := db.Model(&MathsWalletAttempt{}).
		Where("\"userID\" = ? AND \"mathsWalletID\" = ? AND \"createdAt\" > ?", userID, walletID, since).
		Count(&count).Error
	return count, err
}

// ---- Payouts ----

func (p *MathsWalletPayout) Create(payout MathsWalletPayout) (MathsWalletPayout, error) {
	err := db.Create(&payout).Error
	return payout, err
}

// FindOne returns the payout, or a payout with empty ID if none exists.
func (p *MathsWalletPayout) FindOne(id string) (MathsWalletPayout, error) {
	var payout MathsWalletPayout
	err := db.Where("id = ?", id).First(&payout).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return MathsWalletPayout{}, nil
	}
	return payout, err
}

// LatestForWallet returns the wallet's most recent payout, or one with empty ID.
func (p *MathsWalletPayout) LatestForWallet(walletID string) (MathsWalletPayout, error) {
	var payout MathsWalletPayout
	err := db.Where("\"mathsWalletID\" = ?", walletID).
		Order("\"createdAt\" DESC").First(&payout).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return MathsWalletPayout{}, nil
	}
	return payout, err
}

// SetStatus updates only the status/info/address/transaction of a payout.
func (p *MathsWalletPayout) SetStatus(id, status, info, address string, transaction JSONB) error {
	updates := map[string]interface{}{"status": status, "info": info}
	if address != "" {
		updates["address"] = address
	}
	if transaction != nil {
		updates["transaction"] = transaction
	}
	return db.Model(&MathsWalletPayout{}).Where("id = ?", id).Updates(updates).Error
}

// ClaimForRetry moves a HELD or FAILED payout back to PENDING. Returns false
// if the payout was not in a retryable state.
func (p *MathsWalletPayout) ClaimForRetry(id string) (bool, error) {
	res := db.Model(&MathsWalletPayout{}).
		Where("id = ? AND status IN ?", id, []string{"HELD", "FAILED"}).
		Update("status", "PENDING")
	return res.RowsAffected == 1, res.Error
}

// MarkSending atomically moves PENDING -> SENDING so a payout can only be
// sent once.
func (p *MathsWalletPayout) MarkSending(id string) (bool, error) {
	res := db.Model(&MathsWalletPayout{}).
		Where("id = ? AND status = ?", id, "PENDING").
		Update("status", "SENDING")
	return res.RowsAffected == 1, res.Error
}
