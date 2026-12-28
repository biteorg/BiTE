package models

import (
	"time"

	"gorm.io/gorm/clause"
)

// MathsWalletOpen records the first time a BHS user opened a kind of wallet.
// Seed and Level 4 wallets belong to their words, not to a user, so this is
// the only way to count the people who use them.
type MathsWalletOpen struct {
	UserID  string    `gorm:"column:userID;primaryKey" json:"userID"`
	Kind    string    `gorm:"column:kind;primaryKey" json:"kind"` // PUZZLE:<type id>, HUB, SEED, LATTICE, HASH
	FirstAt time.Time `gorm:"column:firstAt;not null" json:"firstAt"`
}

// RecordWalletOpen notes that the user opened this kind of wallet (once).
func RecordWalletOpen(userID, kind string) error {
	return db.Clauses(clause.OnConflict{DoNothing: true}).
		Create(&MathsWalletOpen{UserID: userID, Kind: kind, FirstAt: time.Now()}).Error
}

// walletOpensSQL lists (userID, kind) for every opened wallet, including
// opens from before MathsWalletOpen existed: puzzle copies and Hub accounts.
const walletOpensSQL = `
	SELECT "userID", kind FROM maths_wallet_opens
	UNION
	SELECT "userID", 'PUZZLE:' || "mathsWalletID"::text FROM maths_wallet_user_puzzles
	UNION
	SELECT "userID", kind FROM maths_ledger_accounts WHERE kind = 'HUB'`

// WalletTypeStats is one puzzle wallet type's numbers for the admin.
type WalletTypeStats struct {
	WalletID    string `json:"walletID"`
	Players     int64  `json:"players"`
	Cracked     int64  `json:"cracked"`
	Gifts       int64  `json:"gifts"`
	BalanceSats int64  `json:"balanceSats"`
}

// KindStats is one Lightning wallet kind's numbers for the admin.
type KindStats struct {
	Kind        string `json:"kind"`
	People      int64  `json:"people"`   // BHS users who opened it
	Accounts    int64  `json:"accounts"` // wallets (for word wallets, distinct sets of words)
	BalanceSats int64  `json:"balanceSats"`
}

func PuzzleTypeStats() ([]WalletTypeStats, error) {
	var out []WalletTypeStats
	err := db.Raw(`
		SELECT w.id AS wallet_id,
		       COUNT(p.id) AS players,
		       COUNT(p."crackedAt") AS cracked,
		       COUNT(*) FILTER (WHERE p."giftSats" > 0) AS gifts,
		       COALESCE((SELECT SUM(a."balanceSats") FROM maths_ledger_accounts a WHERE a.kind = 'PUZZLE:' || w.id::text), 0) AS balance_sats
		FROM maths_wallets w
		LEFT JOIN maths_wallet_user_puzzles p ON p."mathsWalletID" = w.id::text
		GROUP BY w.id`).Scan(&out).Error
	return out, err
}

func LightningKindStats(kinds []string) ([]KindStats, error) {
	out := make([]KindStats, 0, len(kinds))
	for _, k := range kinds {
		s := KindStats{Kind: k}
		if err := db.Raw(`SELECT COUNT(DISTINCT "userID") FROM (`+walletOpensSQL+`) o WHERE kind = ?`, k).Scan(&s.People).Error; err != nil {
			return nil, err
		}
		var a struct {
			Accounts int64 `gorm:"column:accounts"`
			Sats     int64 `gorm:"column:sats"`
		}
		if err := db.Raw(`SELECT COUNT(*) AS accounts, COALESCE(SUM("balanceSats"),0) AS sats FROM maths_ledger_accounts WHERE kind = ?`, k).Scan(&a).Error; err != nil {
			return nil, err
		}
		s.Accounts, s.BalanceSats = a.Accounts, a.Sats
		out = append(out, s)
	}
	return out, nil
}

// PeopleWhoOpenedAll counts users who have opened every kind in the list.
func PeopleWhoOpenedAll(kinds []string) (int64, error) {
	if len(kinds) == 0 {
		return 0, nil
	}
	var n int64
	err := db.Raw(`SELECT COUNT(*) FROM (
		SELECT "userID" FROM (`+walletOpensSQL+`) o WHERE kind IN ?
		GROUP BY "userID" HAVING COUNT(DISTINCT kind) = ?) done`, kinds, len(kinds)).Scan(&n).Error
	return n, err
}
