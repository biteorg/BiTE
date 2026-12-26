package models

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

// SITE_TIME_BEAT_SECONDS is how much time one heartbeat adds.
const SITE_TIME_BEAT_SECONDS = 30

// SiteTimeArea maps a URL path to the area it is counted under. Admin
// pages are ADMIN and are left out of the user totals.
func SiteTimeArea(path string) string {
	switch {
	case path == "/u/maths-wallets" || strings.HasPrefix(path, "/u/maths-wallets/"):
		return "MATHS_WALLETS"
	case path == "/u/quizzes" || strings.HasPrefix(path, "/u/quizzes/"):
		return "QUIZZES"
	case path == "/u/chess-puzzles" || strings.HasPrefix(path, "/u/chess-puzzles/"):
		return "CHESS"
	case path == "/a" || strings.HasPrefix(path, "/a/"):
		return "ADMIN"
	default:
		return "OTHER"
	}
}

// AddBeat adds one heartbeat for this visitor/day/area. Beats arriving less
// than 20 seconds after the previous one are ignored, so extra tabs or a
// misbehaving client can't inflate the time.
func (s *SiteTime) AddBeat(visitorID string, userID *string, area string, now time.Time) error {
	day := now.UTC().Truncate(24 * time.Hour)
	return db.Exec(`
		INSERT INTO site_times (id, "visitorID", "userID", day, area, seconds, "lastBeatAt", "createdAt", "updatedAt")
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT ("visitorID", day, area) DO UPDATE SET
			seconds = site_times.seconds + EXCLUDED.seconds,
			"lastBeatAt" = EXCLUDED."lastBeatAt",
			"userID" = COALESCE(EXCLUDED."userID", site_times."userID"),
			"updatedAt" = EXCLUDED."updatedAt"
		WHERE site_times."lastBeatAt" <= EXCLUDED."lastBeatAt" - interval '20 seconds'`,
		uuid.New().String(), visitorID, userID, day, area, SITE_TIME_BEAT_SECONDS, now, now, now,
	).Error
}

type SiteTimeTotals struct {
	TotalSeconds        int64      `gorm:"column:total_seconds" json:"totalSeconds"`
	MathsWalletsSeconds int64      `gorm:"column:maths_wallets_seconds" json:"mathsWalletsSeconds"`
	QuizzesSeconds      int64      `gorm:"column:quizzes_seconds" json:"quizzesSeconds"`
	ChessSeconds        int64      `gorm:"column:chess_seconds" json:"chessSeconds"`
	UniqueVisitors      int64      `gorm:"column:unique_visitors" json:"uniqueVisitors"`
	ActiveUsers7d       int64      `gorm:"column:active_users_7d" json:"activeUsers7d"`
	ActiveUsers30d      int64      `gorm:"column:active_users_30d" json:"activeUsers30d"`
	TrackingSince       *time.Time `gorm:"column:tracking_since" json:"trackingSince"`
}

// Totals summarises all tracked time.
func (s *SiteTime) Totals(now time.Time) (SiteTimeTotals, error) {
	var t SiteTimeTotals
	day := now.UTC().Truncate(24 * time.Hour)
	err := db.Raw(`
		SELECT
			COALESCE(SUM(seconds), 0)                                       AS total_seconds,
			COALESCE(SUM(seconds) FILTER (WHERE area = 'MATHS_WALLETS'), 0) AS maths_wallets_seconds,
			COALESCE(SUM(seconds) FILTER (WHERE area = 'QUIZZES'), 0)       AS quizzes_seconds,
			COALESCE(SUM(seconds) FILTER (WHERE area = 'CHESS'), 0)         AS chess_seconds,
			COUNT(DISTINCT "visitorID")                                     AS unique_visitors,
			COUNT(DISTINCT "userID") FILTER (WHERE day >= ?)                AS active_users_7d,
			COUNT(DISTINCT "userID") FILTER (WHERE day >= ?)                AS active_users_30d,
			MIN("createdAt")                                                AS tracking_since
		FROM site_times
		WHERE area <> 'ADMIN'`,
		day.AddDate(0, 0, -6), day.AddDate(0, 0, -29),
	).Scan(&t).Error
	return t, err
}
