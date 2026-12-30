//go:build integration

package mathswallet

import (
	"errors"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Tibz-Dankan/BiTE/internal/models"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func launchApp() *fiber.App {
	app := fiber.New()
	app.Get("/launch", AdminLaunchEmailStatus)
	app.Post("/launch/test", AdminLaunchEmailTest)
	app.Post("/launch/send", AdminLaunchEmailSend)
	return app
}

func makeLaunchUser(t *testing.T, email, role string, optedIn bool) models.User {
	t.Helper()
	u := models.User{}
	if existing, err := u.FindByEmail(email); err == nil && existing.ID != "" {
		return existing
	}
	// User creation reads internal/data/colors.json relative to the server folder.
	wd, _ := os.Getwd()
	if err := os.Chdir("../../.."); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(wd)
	got, err := u.Create(models.User{ID: uuid.New().String(), Name: "Player " + email[:6], Password: "x", Role: role,
		Email: email, AgreedNewsLetterOrMarketingEmails: optedIn})
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func waitLaunchIdle(t *testing.T) {
	t.Helper()
	for i := 0; i < 200; i++ {
		launchJob.Lock()
		r := launchJob.running
		launchJob.Unlock()
		if !r {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("batch never finished")
}

func TestMathsWalletLaunchEmailSendsOnceToEveryPlayer(t *testing.T) {
	tag := uuid.New().String()[:8]
	var mine []string
	for i := 0; i < 5; i++ {
		e := "launch-" + tag + "-" + string(rune('a'+i)) + "@example.com"
		makeLaunchUser(t, e, "USER", i == 0)
		mine = append(mine, e)
	}
	makeLaunchUser(t, "admin-"+tag+"@example.com", "ADMIN", true)
	makeLaunchUser(t, "stanarua@aol.com", "USER", false) // skipped by reward reminders, included here

	var mu sync.Mutex
	got := map[string]int{}
	oldSend, oldPause := sendLaunchEmail, launchPause
	sendLaunchEmail = func(to, name string) error {
		mu.Lock()
		got[to]++
		mu.Unlock()
		return nil
	}
	launchPause = 0
	t.Cleanup(func() { sendLaunchEmail, launchPause = oldSend, oldPause })
	app := launchApp()

	_, st := call(t, app, "GET", "/launch", "")
	d := st["data"].(map[string]interface{})
	accounts, remaining := int(d["accounts"].(float64)), int(d["remaining"].(float64))
	if remaining < 5 || int(d["optedIn"].(float64)) < 1 || d["from"] != "BiTE Support <support@contact.bitcoinhighschool.com>" {
		t.Fatalf("status: %v", d)
	}

	if code, _ := call(t, app, "POST", "/launch/send", `{}`); code != 400 {
		t.Fatalf("send without SEND: %d", code)
	}

	// Batch 1 is capped.
	t.Setenv("MATHS_WALLETS_EMAIL_DAILY_CAP", "3")
	if code, out := call(t, app, "POST", "/launch/send", `{"confirm":"SEND"}`); code != 202 {
		t.Fatalf("batch 1: %d %v", code, out)
	}
	waitLaunchIdle(t)
	if len(got) != 3 {
		t.Fatalf("batch 1 sent %d, want 3 (cap)", len(got))
	}
	if code, _ := call(t, app, "POST", "/launch/send", `{"confirm":"SEND"}`); code != 429 {
		t.Fatalf("over the daily cap: %d", code)
	}
	_, st = call(t, app, "GET", "/launch", "")
	d = st["data"].(map[string]interface{})
	if int(d["allowance"].(float64)) != 0 || d["nextBatchAt"] == nil || int(d["remaining"].(float64)) != remaining-3 {
		t.Fatalf("after batch 1: %v", d)
	}

	// A failure stops the batch without recording that person.
	t.Setenv("MATHS_WALLETS_EMAIL_DAILY_CAP", "1000")
	sendLaunchEmail = func(to, name string) error { return errors.New("quota exceeded") }
	call(t, app, "POST", "/launch/send", `{"confirm":"SEND"}`)
	waitLaunchIdle(t)
	_, st = call(t, app, "GET", "/launch", "")
	d = st["data"].(map[string]interface{})
	job := d["job"].(map[string]interface{})
	if !strings.Contains(job["lastError"].(string), "quota exceeded") || int(d["remaining"].(float64)) != remaining-3 {
		t.Fatalf("after a failure: %v", d)
	}

	// Batch 2 sends the rest; nobody twice.
	sendLaunchEmail = func(to, name string) error {
		mu.Lock()
		got[to]++
		mu.Unlock()
		return nil
	}
	if code, out := call(t, app, "POST", "/launch/send", `{"confirm":"SEND"}`); code != 202 {
		t.Fatalf("batch 2: %d %v", code, out)
	}
	waitLaunchIdle(t)
	for to, n := range got {
		if n != 1 {
			t.Fatalf("%s was sent it %d times", to, n)
		}
	}
	if len(got) != accounts {
		t.Fatalf("sent to %d of %d accounts", len(got), accounts)
	}
	for _, e := range mine {
		if got[e] != 1 {
			t.Fatalf("%s was not sent it", e)
		}
	}
	if got["admin-"+tag+"@example.com"] != 0 {
		t.Fatalf("an admin was sent it: %v", got)
	}
	if got["stanarua@aol.com"] != 1 {
		t.Fatalf("the reward reminders' skipped addresses should be included: %v", got)
	}
	if code, _ := call(t, app, "POST", "/launch/send", `{"confirm":"SEND"}`); code != 409 {
		t.Fatalf("after everyone: %d", code)
	}

	// The test email goes to the given address only and is not recorded.
	before := len(got)
	if code, out := call(t, app, "POST", "/launch/test", `{"email":"me@example.org","name":"Maali Marvin"}`); code != 200 {
		t.Fatalf("test email: %d %v", code, out)
	}
	if got["me@example.org"] != 1 || len(got) != before+1 {
		t.Fatalf("test email not sent: %v", got)
	}
	if code, _ := call(t, app, "POST", "/launch/test", `{"email":"Me <me@example.org>"}`); code != 400 {
		t.Fatalf("named test address: %d", code)
	}
	ids, _ := models.AnnouncedUserIDs()
	if len(ids) != accounts {
		t.Fatalf("recorded %d, want %d", len(ids), accounts)
	}
}
