package mathswallet

import (
	"fmt"
	"net/mail"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Tibz-Dankan/BiTE/internal/models"
	"github.com/Tibz-Dankan/BiTE/internal/pkg"
	"github.com/gofiber/fiber/v2"
)

// The Maths Wallets launch email, sent from the admin page to every player
// account (role USER, any usable address), in batches that fit Resend's free plan: at most
// launchDailyCap() in any 24 hours, one a second. Each person is recorded
// once sent, so nobody is sent it twice, even across restarts.

// Swapped in tests.
var sendLaunchEmail = func(to, name string) error {
	e := pkg.Email{Recipient: to}
	return e.SendMathsWalletsLaunch(name)
}
var launchPause = time.Second

var launchJob = struct {
	sync.Mutex
	running   bool
	sentRun   int
	toSendRun int
	lastError string
}{}

// launchDailyCap leaves room in Resend's 100/day for password resets etc.
func launchDailyCap() int {
	if n, err := strconv.Atoi(os.Getenv("MATHS_WALLETS_EMAIL_DAILY_CAP")); err == nil && n > 0 && n <= 1000 {
		return n
	}
	return 90
}

type launchPerson struct{ ID, Email, Name string }

// launchAudience: every player account with a usable address.
func launchAudience() (all []launchPerson, optedIn int, err error) {
	u := models.User{}
	users, err := u.FindByRole("USER")
	if err != nil {
		return nil, 0, err
	}
	for _, x := range users {
		email := strings.TrimSpace(x.Email)
		if email == "" {
			continue
		}
		if a, e := mail.ParseAddress(email); e != nil || a.Address != email {
			continue
		}
		name := strings.TrimSpace(x.Name)
		if name == "" {
			name = "there"
		}
		all = append(all, launchPerson{ID: x.ID, Email: email, Name: name})
		if x.AgreedNewsLetterOrMarketingEmails {
			optedIn++
		}
	}
	sort.Slice(all, func(i, j int) bool { return all[i].Email < all[j].Email })
	return all, optedIn, nil
}

func launchStatus() (fiber.Map, []launchPerson, int, error) {
	all, optedIn, err := launchAudience()
	if err != nil {
		return nil, nil, 0, err
	}
	sentIDs, err := models.AnnouncedUserIDs()
	if err != nil {
		return nil, nil, 0, err
	}
	var pending []launchPerson
	for _, p := range all {
		if !sentIDs[p.ID] {
			pending = append(pending, p)
		}
	}
	since := time.Now().Add(-24 * time.Hour)
	sent24, err := models.AnnouncementsSince(since)
	if err != nil {
		return nil, nil, 0, err
	}
	allowance := launchDailyCap() - int(sent24)
	if allowance < 0 {
		allowance = 0
	}
	var nextBatchAt *time.Time
	if allowance == 0 {
		if oldest, err := models.OldestAnnouncementSince(since); err == nil && oldest != nil {
			t := oldest.Add(24 * time.Hour)
			nextBatchAt = &t
		}
	}
	launchJob.Lock()
	job := fiber.Map{"running": launchJob.running, "sent": launchJob.sentRun, "toSend": launchJob.toSendRun, "lastError": launchJob.lastError}
	launchJob.Unlock()
	return fiber.Map{
		"accounts":    len(all),
		"optedIn":     optedIn,
		"sent":        len(sentIDs),
		"remaining":   len(pending),
		"sentLast24h": sent24,
		"dailyCap":    launchDailyCap(),
		"allowance":   allowance,
		"nextBatchAt": nextBatchAt,
		"from":        pkg.MathsWalletsLaunchFrom(),
		"subject":     pkg.MathsWalletsLaunchSubject,
		"job":         job,
	}, pending, allowance, nil
}

// AdminLaunchEmailStatus: GET /mathswallet/admin/launch-email
var AdminLaunchEmailStatus = func(c *fiber.Ctx) error {
	status, _, _, err := launchStatus()
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"status": "success", "data": status})
}

// AdminLaunchEmailTest sends one copy to an address (not recorded).
// POST /mathswallet/admin/launch-email/test {email, name}
var AdminLaunchEmailTest = func(c *fiber.Ctx) error {
	in := struct {
		Email string `json:"email"`
		Name  string `json:"name"`
	}{}
	if err := c.BodyParser(&in); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Give an email address.")
	}
	a, err := mail.ParseAddress(strings.TrimSpace(in.Email))
	if err != nil || a.Name != "" {
		return fiber.NewError(fiber.StatusBadRequest, "Give one plain email address.")
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		name = "there"
	}
	if err := sendLaunchEmail(a.Address, name); err != nil {
		return fiber.NewError(fiber.StatusBadGateway, "Resend refused the test email: "+err.Error())
	}
	return c.JSON(fiber.Map{"status": "success", "message": "Test email sent to " + a.Address})
}

// AdminLaunchEmailSend starts the next batch in the background.
// POST /mathswallet/admin/launch-email/send {confirm: "SEND"}
var AdminLaunchEmailSend = func(c *fiber.Ctx) error {
	in := struct {
		Confirm string `json:"confirm"`
	}{}
	_ = c.BodyParser(&in)
	if in.Confirm != "SEND" {
		return fiber.NewError(fiber.StatusBadRequest, `Type SEND to confirm.`)
	}
	launchJob.Lock()
	if launchJob.running {
		launchJob.Unlock()
		return fiber.NewError(fiber.StatusConflict, "A batch is already sending.")
	}
	launchJob.running = true
	launchJob.Unlock()

	_, pending, allowance, err := launchStatus()
	fail := func(code int, msg string) error {
		launchJob.Lock()
		launchJob.running = false
		launchJob.Unlock()
		return fiber.NewError(code, msg)
	}
	switch {
	case err != nil:
		return fail(fiber.StatusInternalServerError, err.Error())
	case len(pending) == 0:
		return fail(fiber.StatusConflict, "Everyone has already been sent the email.")
	case allowance == 0:
		return fail(fiber.StatusTooManyRequests, "Today's limit is reached. The next batch can go once 24 hours have passed since the last one started.")
	}
	batch := pending
	if len(batch) > allowance {
		batch = batch[:allowance]
	}
	launchJob.Lock()
	launchJob.sentRun, launchJob.toSendRun, launchJob.lastError = 0, len(batch), ""
	launchJob.Unlock()

	go runLaunchBatch(batch)
	return c.Status(fiber.StatusAccepted).JSON(fiber.Map{"status": "success", "message": fmt.Sprintf("Sending to %d people, one a second.", len(batch)), "toSend": len(batch)})
}

func runLaunchBatch(batch []launchPerson) {
	defer func() {
		if r := recover(); r != nil {
			launchJob.Lock()
			launchJob.lastError = fmt.Sprintf("Stopped unexpectedly: %v", r)
			launchJob.Unlock()
		}
		launchJob.Lock()
		launchJob.running = false
		launchJob.Unlock()
	}()
	for i, p := range batch {
		if i > 0 {
			time.Sleep(launchPause)
		}
		if err := sendLaunchEmail(p.Email, p.Name); err != nil {
			launchJob.Lock()
			launchJob.lastError = fmt.Sprintf("Stopped at %s: %v. Nobody after them was sent it; press Send again later to carry on.", p.Email, err)
			launchJob.Unlock()
			return
		}
		if err := models.RecordAnnouncement(p.ID, p.Email); err != nil {
			// Sent but not recorded: stop rather than risk sending twice.
			launchJob.Lock()
			launchJob.lastError = fmt.Sprintf("Sent to %s but could not record it (%v). Stopped so nobody gets it twice.", p.Email, err)
			launchJob.sentRun++
			launchJob.Unlock()
			return
		}
		launchJob.Lock()
		launchJob.sentRun++
		launchJob.Unlock()
	}
}
