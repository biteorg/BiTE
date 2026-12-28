package models

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Puzzle wallets (Levels 1-2): every user gets their own copy of each wallet
// type, with its own random puzzle. The puzzle's answer is the wallet's key.
// The balance lives in the ledger (kind "PUZZLE:<wallet type id>").

// MathsWalletUserPuzzle is one user's puzzle for one wallet type.
type MathsWalletUserPuzzle struct {
	ID            string     `gorm:"column:id;type:uuid;primaryKey" json:"id"`
	UserID        string     `gorm:"column:userID;not null;uniqueIndex:idx_mwup_user_wallet" json:"-"`
	MathsWalletID string     `gorm:"column:mathsWalletID;not null;uniqueIndex:idx_mwup_user_wallet;index" json:"mathsWalletID"`
	Clue          string     `gorm:"column:clue;type:text;not null" json:"clue"`
	Hint          string     `gorm:"column:hint;type:text;default:''" json:"hint"`
	AnswerSalt    string     `gorm:"column:answerSalt;not null" json:"-"`
	AnswerHash    string     `gorm:"column:answerHash;not null" json:"-"`
	CrackedAt     *time.Time `gorm:"column:crackedAt" json:"crackedAt"`
	GiftSats      int64      `gorm:"column:giftSats;not null;default:0" json:"giftSats"`
	CreatedAt     time.Time  `gorm:"column:createdAt" json:"createdAt"`
}

func (p *MathsWalletUserPuzzle) BeforeCreate(tx *gorm.DB) error {
	tx.Statement.SetColumn("ID", uuid.New().String())
	return nil
}

// PuzzleLedgerKind is the ledger kind holding a puzzle wallet's balance.
func PuzzleLedgerKind(walletID string) string { return "PUZZLE:" + walletID }

// GetOrCreateUserPuzzle returns the user's puzzle for a wallet type, making
// it with makeNew the first time. Two racing requests end with one puzzle.
func GetOrCreateUserPuzzle(userID, walletID string, makeNew func() (MathsWalletUserPuzzle, error)) (MathsWalletUserPuzzle, error) {
	var found MathsWalletUserPuzzle
	err := db.Where(`"userID" = ? AND "mathsWalletID" = ?`, userID, walletID).First(&found).Error
	if err == nil {
		return found, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return found, err
	}
	p, err := makeNew()
	if err != nil {
		return found, err
	}
	p.UserID, p.MathsWalletID = userID, walletID
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&p).Error; err != nil {
		return found, err
	}
	err = db.Where(`"userID" = ? AND "mathsWalletID" = ?`, userID, walletID).First(&found).Error
	return found, err
}

// CountGifts is how many users have received the first-crack gift for a wallet type.
func CountGifts(walletID string) (int64, error) {
	var n int64
	err := db.Model(&MathsWalletUserPuzzle{}).Where(`"mathsWalletID" = ? AND "giftSats" > 0`, walletID).Count(&n).Error
	return n, err
}

// MarkPuzzleCracked records the user's first correct answer, and gives the
// first-crack gift while fewer than maxGifts users of this wallet type have
// had one. Returns the sats given (0 if already cracked, no gifts left, or
// the wallet is full). Safe under concurrent calls: the wallet type row is
// locked, so at most maxGifts gifts are ever given.
func MarkPuzzleCracked(puzzleID, accountID string, giftSats, maxGifts, capSats int64) (int64, error) {
	var given int64
	err := db.Transaction(func(tx *gorm.DB) error {
		var p MathsWalletUserPuzzle
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", puzzleID).First(&p).Error; err != nil {
			return err
		}
		if p.CrackedAt != nil {
			return nil
		}
		now := time.Now()
		if err := tx.Model(&MathsWalletUserPuzzle{}).Where("id = ?", p.ID).Update("crackedAt", now).Error; err != nil {
			return err
		}
		// Serialise gift-giving per wallet type.
		if err := tx.Exec(`SELECT id FROM maths_wallets WHERE id = ? FOR UPDATE`, p.MathsWalletID).Error; err != nil {
			return err
		}
		var gifted int64
		if err := tx.Model(&MathsWalletUserPuzzle{}).Where(`"mathsWalletID" = ? AND "giftSats" > 0`, p.MathsWalletID).Count(&gifted).Error; err != nil {
			return err
		}
		if gifted >= maxGifts || giftSats <= 0 {
			return nil
		}
		acc, err := lockAccount(tx, accountID)
		if err != nil {
			return err
		}
		amount := giftSats
		if room := capSats - acc.BalanceSats; amount > room {
			amount = room
		}
		if amount <= 0 {
			return nil
		}
		if err := addToBalance(tx, accountID, amount); err != nil {
			return err
		}
		if err := tx.Create(&MathsLedgerEntry{AccountID: accountID, Kind: LedgerEntryGift, AmountSats: amount,
			Status: LedgerEntrySettled, Counterparty: "First-crack gift"}).Error; err != nil {
			return err
		}
		if err := tx.Model(&MathsWalletUserPuzzle{}).Where("id = ?", p.ID).Update("giftSats", amount).Error; err != nil {
			return err
		}
		given = amount
		return nil
	})
	return given, err
}
