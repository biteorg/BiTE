//go:build integration

package models

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestSiteTimeBeatsAndTotals(t *testing.T) {
	s := SiteTime{}
	visitor := uuid.New().String()
	user := "user-" + uuid.New().String()[:8]
	// 01:00 UTC today, so the 90 seconds of beats never cross midnight.
	start := time.Now().UTC().Truncate(24 * time.Hour).Add(time.Hour)

	before, err := s.Totals(start)
	if err != nil {
		t.Fatalf("Totals before: %v", err)
	}

	beats := []struct {
		at     time.Duration
		userID *string
		area   string
	}{
		{0, nil, "MATHS_WALLETS"},
		{10 * time.Second, nil, "MATHS_WALLETS"}, // too soon: ignored
		{30 * time.Second, &user, "MATHS_WALLETS"},
		{60 * time.Second, nil, "MATHS_WALLETS"}, // keeps user
		{90 * time.Second, &user, "ADMIN"},       // admin: excluded from totals
	}
	for i, b := range beats {
		if err := s.AddBeat(visitor, b.userID, b.area, start.Add(b.at)); err != nil {
			t.Fatalf("beat %d: %v", i, err)
		}
	}

	after, err := s.Totals(start)
	if err != nil {
		t.Fatalf("Totals after: %v", err)
	}
	if got := after.MathsWalletsSeconds - before.MathsWalletsSeconds; got != 90 {
		t.Fatalf("want 90s more Maths Wallets time (3 counted beats), got %d", got)
	}
	if got := after.TotalSeconds - before.TotalSeconds; got != 90 {
		t.Fatalf("admin time must not be in the total; total grew by %d", got)
	}
	if got := after.UniqueVisitors - before.UniqueVisitors; got != 1 {
		t.Fatalf("want 1 new unique visitor, got %d", got)
	}
	if after.ActiveUsers7d-before.ActiveUsers7d != 1 {
		t.Fatalf("signed-in user should count as active: before %d after %d", before.ActiveUsers7d, after.ActiveUsers7d)
	}

	for _, c := range []struct{ path, want string }{
		{"/u/maths-wallets", "MATHS_WALLETS"},
		{"/u/maths-wallets/w/caesar-1", "MATHS_WALLETS"},
		{"/u/maths-walletsX", "OTHER"},
		{"/u/quizzes/abc", "QUIZZES"},
		{"/u/chess-puzzles", "CHESS"},
		{"/a/dashboard", "ADMIN"},
		{"/", "OTHER"},
	} {
		if got := SiteTimeArea(c.path); got != c.want {
			t.Errorf("SiteTimeArea(%q) = %s, want %s", c.path, got, c.want)
		}
	}
}

func TestMathsWalletStatsAndLinks(t *testing.T) {
	l := MathsWalletLinkClick{}
	now := time.Now()
	before, err := l.Stats(now)
	if err != nil {
		t.Fatalf("Stats before: %v", err)
	}
	href := "https://en.wikipedia.org/wiki/Caesar_cipher#" + uuid.New().String()[:6]
	for _, u := range []string{"a", "b", "a"} {
		if err := l.Create(MathsWalletLinkClick{UserID: u, Href: href, PageSlug: "caesar"}); err != nil {
			t.Fatalf("create click: %v", err)
		}
	}
	after, err := l.Stats(now)
	if err != nil {
		t.Fatalf("Stats after: %v", err)
	}
	if after.LinkClicks-before.LinkClicks != 3 || after.LinkClicks30d-before.LinkClicks30d != 3 {
		t.Fatalf("want 3 more clicks: %+v -> %+v", before, after)
	}
	top, err := l.TopLinks(50)
	if err != nil {
		t.Fatalf("TopLinks: %v", err)
	}
	found := false
	for _, x := range top {
		if x.Href == href && x.Clicks == 3 {
			found = true
		}
	}
	if !found {
		t.Fatalf("link with 3 clicks missing from top links: %+v", top)
	}
	if _, err := l.SiteExtras(now); err != nil {
		t.Fatalf("SiteExtras: %v", err)
	}
}
