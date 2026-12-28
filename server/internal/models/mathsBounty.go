package models

import (
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// MathsWalletBounty is a standing prize for cracking a Level 3-4 wallet type.
// Its public key is made once and the private key is thrown away at once, so
// nobody knows it. Whoever signs a claim with it must have cracked the maths.
type MathsWalletBounty struct {
	Kind            string     `gorm:"column:kind;primaryKey" json:"kind"` // HUB, SEED, LATTICE, HASH
	PublicKey       string     `gorm:"column:publicKey;type:text;not null" json:"publicKey"`
	AmountSats      int64      `gorm:"column:amountSats;not null" json:"amountSats"`
	CreatedAt       time.Time  `gorm:"column:createdAt" json:"createdAt"`
	ClaimedAt       *time.Time `gorm:"column:claimedAt" json:"claimedAt"`
	ClaimedByUserID string     `gorm:"column:claimedByUserID;default:''" json:"-"`
}

var ErrBountyClaimed = errors.New("this bounty has already been claimed")

// EnsureBounty returns the bounty for a kind, making it with newPublicKey the
// first time (racing calls keep one; any other new key is simply discarded).
func EnsureBounty(kind string, amountSats int64, newPublicKey func() (string, error)) (MathsWalletBounty, error) {
	var b MathsWalletBounty
	err := db.Where("kind = ?", kind).First(&b).Error
	if err == nil {
		return b, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return b, err
	}
	pub, err := newPublicKey()
	if err != nil {
		return b, err
	}
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).
		Create(&MathsWalletBounty{Kind: kind, PublicKey: pub, AmountSats: amountSats}).Error; err != nil {
		return b, err
	}
	err = db.Where("kind = ?", kind).First(&b).Error
	return b, err
}

// ClaimBounty pays the bounty into the winner's ledger account, once ever.
func ClaimBounty(kind, userID, accountID string) (int64, error) {
	var paid int64
	err := db.Transaction(func(tx *gorm.DB) error {
		var b MathsWalletBounty
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("kind = ?", kind).First(&b).Error; err != nil {
			return err
		}
		if b.ClaimedAt != nil {
			return ErrBountyClaimed
		}
		now := time.Now()
		if err := tx.Model(&MathsWalletBounty{}).Where("kind = ?", kind).
			Updates(map[string]interface{}{"claimedAt": now, "claimedByUserID": userID}).Error; err != nil {
			return err
		}
		if _, err := lockAccount(tx, accountID); err != nil {
			return err
		}
		if err := addToBalance(tx, accountID, b.AmountSats); err != nil {
			return err
		}
		if err := tx.Create(&MathsLedgerEntry{AccountID: accountID, Kind: LedgerEntryGift, AmountSats: b.AmountSats,
			Status: LedgerEntrySettled, Counterparty: "Bounty: cracked the " + kind + " wallet"}).Error; err != nil {
			return err
		}
		paid = b.AmountSats
		return nil
	})
	return paid, err
}
