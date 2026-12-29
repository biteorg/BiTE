//go:build integration

package mathswallet

import (
	"testing"

	"github.com/Tibz-Dankan/BiTE/internal/models"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func appsTestApp(userID string) *fiber.App {
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error { c.Locals("userID", userID); return c.Next() })
	app.Get("/apps", GetWalletApps)
	app.Post("/apps/:app/download", DownloadWalletApp)
	app.Get("/stats", AdminWalletStats)
	return app
}

func TestMathsWalletAppDownloadsAreCounted(t *testing.T) {
	user := "u-apk-" + uuid.New().String()[:6]
	other := "u-apk2-" + uuid.New().String()[:6]
	puzzle := newWalletType(t, "CAESAR", "ACTIVE")
	app := appsTestApp(user)

	// Not set up yet: no buttons, no downloads.
	t.Setenv("MATHS_WALLETS_APK_BASE_URL", "")
	if _, out := call(t, app, "GET", "/apps", ""); out["data"].(map[string]interface{})["enabled"] != false {
		t.Fatalf("apps must be off until the APK address is set: %v", out)
	}
	if code, _ := call(t, app, "POST", "/apps/hub/download", ""); code != 404 {
		t.Fatalf("download before set-up: %d", code)
	}
	t.Setenv("MATHS_WALLETS_APK_BASE_URL", "http://example.com/apks")
	if code, _ := call(t, app, "POST", "/apps/hub/download", ""); code != 404 {
		t.Fatalf("a plain-http APK address must be refused: %d", code)
	}

	t.Setenv("MATHS_WALLETS_APK_BASE_URL", "https://example.com/apks/")
	if _, out := call(t, app, "GET", "/apps", ""); out["data"].(map[string]interface{})["enabled"] != true {
		t.Fatalf("apps should be on: %v", out)
	}
	for i := 0; i < 2; i++ {
		code, out := call(t, app, "POST", "/apps/HUB/download", "")
		if code != 200 || out["data"].(map[string]interface{})["url"] != "https://example.com/apks/maths-wallet-hub.apk" {
			t.Fatalf("hub download: %d %v", code, out)
		}
	}
	code, out := call(t, app, "POST", "/apps/"+puzzle.Slug+"/download", "")
	if code != 200 || out["data"].(map[string]interface{})["url"] != "https://example.com/apks/maths-wallet-"+puzzle.Slug+".apk" {
		t.Fatalf("puzzle download: %d %v", code, out)
	}
	call(t, appsTestApp(other), "POST", "/apps/hub/download", "")
	for _, bad := range []string{"falcon", "no-such-wallet-x", "..%2Fetc"} {
		if code, _ := call(t, app, "POST", "/apps/"+bad+"/download", ""); code != 404 {
			t.Fatalf("download of %q: %d", bad, code)
		}
	}

	got, err := models.AppDownloads()
	if err != nil {
		t.Fatal(err)
	}
	if got[puzzle.Slug].People != 1 || got[puzzle.Slug].Downloads != 1 {
		t.Fatalf("puzzle app counts: %+v", got[puzzle.Slug])
	}
	if got["hub"].People < 2 || got["hub"].Downloads < 3 {
		t.Fatalf("hub app counts: %+v", got["hub"])
	}

	_, stats := call(t, app, "GET", "/stats", "")
	d := stats["data"].(map[string]interface{})
	if d["appsEnabled"] != true {
		t.Fatalf("stats should say apps are on: %v", d["appsEnabled"])
	}
	found := false
	for _, r := range d["puzzleTypes"].([]interface{}) {
		m := r.(map[string]interface{})
		if m["slug"] == puzzle.Slug {
			found = m["appPeople"].(float64) == 1 && m["appDownloads"].(float64) == 1
		}
	}
	for _, r := range d["lightning"].([]interface{}) {
		m := r.(map[string]interface{})
		if m["kind"] == "HUB" && m["appDownloads"].(float64) < 3 {
			t.Fatalf("hub stats row: %v", m)
		}
	}
	if !found {
		t.Fatal("puzzle stats row has no download numbers")
	}
}
