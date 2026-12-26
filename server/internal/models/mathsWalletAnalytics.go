package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func (l *MathsWalletLinkClick) BeforeCreate(tx *gorm.DB) error {
	tx.Statement.SetColumn("ID", uuid.New().String())
	return nil
}

func (l *MathsWalletLinkClick) Create(click MathsWalletLinkClick) error {
	return db.Create(&click).Error
}

type MathsWalletStats struct {
	Wallets         int64 `gorm:"column:wallets" json:"wallets"`
	WalletsActive   int64 `gorm:"column:wallets_active" json:"walletsActive"`
	WalletsCracked  int64 `gorm:"column:wallets_cracked" json:"walletsCracked"`
	WalletsPaused   int64 `gorm:"column:wallets_paused" json:"walletsPaused"`
	SatsInWallets   int64 `gorm:"column:sats_in_wallets" json:"satsInWallets"`
	Players         int64 `gorm:"column:players" json:"players"`
	FactsAccepted   int64 `gorm:"column:facts_accepted" json:"factsAccepted"`
	Attempts        int64 `gorm:"column:attempts" json:"attempts"`
	CorrectAttempts int64 `gorm:"column:correct_attempts" json:"correctAttempts"`
	Crackers        int64 `gorm:"column:crackers" json:"crackers"`
	PrizesPaid      int64 `gorm:"column:prizes_paid" json:"prizesPaid"`
	SatsPaid        int64 `gorm:"column:sats_paid" json:"satsPaid"`
	PrizesUnpaid    int64 `gorm:"column:prizes_unpaid" json:"prizesUnpaid"`
	SatsUnpaid      int64 `gorm:"column:sats_unpaid" json:"satsUnpaid"`
	WikiPages       int64 `gorm:"column:wiki_pages" json:"wikiPages"`
	InfoPages       int64 `gorm:"column:info_pages" json:"infoPages"`
	FactsPages      int64 `gorm:"column:facts_pages" json:"factsPages"`
	LinkClicks      int64 `gorm:"column:link_clicks" json:"linkClicks"`
	LinkClicks30d   int64 `gorm:"column:link_clicks_30d" json:"linkClicks30d"`
	LinkClickers    int64 `gorm:"column:link_clickers" json:"linkClickers"`
}

type MathsWalletTopLink struct {
	Href   string `gorm:"column:href" json:"href"`
	Clicks int64  `gorm:"column:clicks" json:"clicks"`
}

// Stats summarises Maths Wallets activity for the admin dashboard.
func (l *MathsWalletLinkClick) Stats(now time.Time) (MathsWalletStats, error) {
	var s MathsWalletStats
	err := db.Raw(`
		SELECT
			(SELECT COUNT(*) FROM maths_wallets)                                        AS wallets,
			(SELECT COUNT(*) FROM maths_wallets WHERE status = 'ACTIVE')                AS wallets_active,
			(SELECT COUNT(*) FROM maths_wallets WHERE status = 'CRACKED')               AS wallets_cracked,
			(SELECT COUNT(*) FROM maths_wallets WHERE status = 'PAUSED')                AS wallets_paused,
			(SELECT COALESCE(SUM("balanceSats"), 0) FROM maths_wallets WHERE status <> 'CRACKED') AS sats_in_wallets,
			(SELECT COUNT(DISTINCT "userID") FROM maths_wallet_agreements)              AS players,
			(SELECT COUNT(*) FROM maths_wallet_agreements)                              AS facts_accepted,
			(SELECT COUNT(*) FROM maths_wallet_attempts)                                AS attempts,
			(SELECT COUNT(*) FROM maths_wallet_attempts WHERE correct)                  AS correct_attempts,
			(SELECT COUNT(DISTINCT "userID") FROM maths_wallet_attempts WHERE correct)  AS crackers,
			(SELECT COUNT(*) FROM maths_wallet_payouts WHERE status = 'COMPLETED')      AS prizes_paid,
			(SELECT COALESCE(SUM("amountSats"), 0) FROM maths_wallet_payouts WHERE status = 'COMPLETED') AS sats_paid,
			(SELECT COUNT(*) FROM maths_wallet_payouts WHERE status <> 'COMPLETED')     AS prizes_unpaid,
			(SELECT COALESCE(SUM("amountSats"), 0) FROM maths_wallet_payouts WHERE status <> 'COMPLETED') AS sats_unpaid,
			(SELECT COUNT(*) FROM maths_wallet_pages WHERE kind = 'WIKI')               AS wiki_pages,
			(SELECT COUNT(*) FROM maths_wallet_pages WHERE kind = 'WALLET_INFO')        AS info_pages,
			(SELECT COUNT(*) FROM maths_wallet_pages WHERE kind = 'FACTS')              AS facts_pages,
			(SELECT COUNT(*) FROM maths_wallet_link_clicks)                             AS link_clicks,
			(SELECT COUNT(*) FROM maths_wallet_link_clicks WHERE "createdAt" >= ?)     AS link_clicks_30d,
			(SELECT COUNT(DISTINCT "userID") FROM maths_wallet_link_clicks)             AS link_clickers`,
		now.AddDate(0, 0, -30),
	).Scan(&s).Error
	return s, err
}

// TopLinks returns the most-clicked learning links.
func (l *MathsWalletLinkClick) TopLinks(limit int) ([]MathsWalletTopLink, error) {
	var links []MathsWalletTopLink
	err := db.Raw(`
		SELECT href, COUNT(*) AS clicks
		FROM maths_wallet_link_clicks
		GROUP BY href
		ORDER BY clicks DESC, href ASC
		LIMIT ?`, limit).Scan(&links).Error
	return links, err
}

// ---- extra site totals ----

type SiteExtraTotals struct {
	VisitorsByIP            int64 `gorm:"column:visitors_by_ip" json:"visitorsByIP"`
	SiteVisits30d           int64 `gorm:"column:site_visits_30d" json:"siteVisits30d"`
	Signups30d              int64 `gorm:"column:signups_30d" json:"signups30d"`
	VerifiedRewardAddresses int64 `gorm:"column:verified_reward_addresses" json:"verifiedRewardAddresses"`
}

// SiteExtras counts things the original dashboard did not show.
func (l *MathsWalletLinkClick) SiteExtras(now time.Time) (SiteExtraTotals, error) {
	var t SiteExtraTotals
	since := now.AddDate(0, 0, -30)
	err := db.Raw(`
		SELECT
			(SELECT COUNT(DISTINCT "locationID") FROM site_visits)               AS visitors_by_ip,
			(SELECT COUNT(*) FROM site_visits WHERE "createdAt" >= ?)            AS site_visits_30d,
			(SELECT COUNT(*) FROM users WHERE "createdAt" >= ?)                  AS signups_30d,
			(SELECT COUNT(DISTINCT "userID") FROM sats_reward_addresses WHERE "isVerified") AS verified_reward_addresses`,
		since, since,
	).Scan(&t).Error
	return t, err
}
