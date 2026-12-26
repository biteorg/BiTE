//go:build integration

package models

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

// Runs the per-user activity queries against the real, auto-migrated schema,
// so any wrong table or column name fails here rather than in production.
func TestUserActivityQueries(t *testing.T) {
	userID := uuid.New().String()
	email := "activity-" + userID[:8] + "@example.com"
	if err := db.Exec(`INSERT INTO users (id, name, password, role, email, "createdAt", "updatedAt")
		VALUES (?, 'Activity Test', 'x', 'USER', ?, now(), now())`, userID, email).Error; err != nil {
		t.Fatalf("insert user: %v", err)
	}

	s := SiteTime{}
	now := time.Now()
	if err := s.AddBeat(uuid.New().String(), &userID, "MATHS_WALLETS", now); err != nil {
		t.Fatalf("beat: %v", err)
	}
	click := MathsWalletLinkClick{}
	if err := click.Create(MathsWalletLinkClick{UserID: userID, Href: "https://en.wikipedia.org/wiki/Caesar_cipher"}); err != nil {
		t.Fatalf("click: %v", err)
	}

	u := User{}
	sum, err := u.FindUserActivity(userID)
	if err != nil {
		t.Fatalf("FindUserActivity: %v", err)
	}
	if sum.ID != userID || sum.Email != email {
		t.Fatalf("wrong user in summary: %+v", sum)
	}
	if sum.SecondsMaths != SITE_TIME_BEAT_SECONDS || sum.SecondsOnSite != SITE_TIME_BEAT_SECONDS || sum.ActiveDays != 1 {
		t.Fatalf("time totals wrong: maths %d site %d days %d", sum.SecondsMaths, sum.SecondsOnSite, sum.ActiveDays)
	}
	if sum.MWLinkClicks != 1 {
		t.Fatalf("want 1 link click, got %d", sum.MWLinkClicks)
	}

	events, err := u.FindUserActivityTimeline(userID, 100)
	if err != nil {
		t.Fatalf("FindUserActivityTimeline: %v", err)
	}
	if len(events) != 1 || events[0].Kind != "MW_LINK" {
		t.Fatalf("want one MW_LINK event, got %+v", events)
	}

	days, err := u.FindUserActivityDays(userID, 30)
	if err != nil {
		t.Fatalf("FindUserActivityDays: %v", err)
	}
	if len(days) != 30 {
		t.Fatalf("want 30 days, got %d", len(days))
	}
	var total int64
	for _, d := range days {
		total += d.Seconds
	}
	if total != SITE_TIME_BEAT_SECONDS {
		t.Fatalf("daily seconds should add up to %d, got %d", SITE_TIME_BEAT_SECONDS, total)
	}

	missing, err := u.FindUserActivity(uuid.New().String())
	if err != nil || missing.ID != "" {
		t.Fatalf("unknown user should give an empty summary: %+v %v", missing, err)
	}
}
