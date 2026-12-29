package contact

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Tibz-Dankan/BiTE/internal/pkg"
	"github.com/gofiber/fiber/v2"
)

type sent struct{ to, name, email, subject, message string }

func setup(t *testing.T) (*fiber.App, *[]sent) {
	t.Helper()
	got := &[]sent{}
	old := send
	send = func(to, name, email, subject, message string) error {
		*got = append(*got, sent{to, name, email, subject, message})
		return nil
	}
	t.Cleanup(func() { send = old })
	limits.Lock()
	limits.byIP = map[string][]time.Time{}
	limits.all = nil
	limits.Unlock()
	app := fiber.New()
	app.Post("/contact", func(c *fiber.Ctx) error {
		c.Locals("clientIP", c.Get("X-Test-IP"))
		return c.Next()
	}, SendContactMessage)
	return app, got
}

func post(t *testing.T, app *fiber.App, ip string, body map[string]string) (int, string) {
	t.Helper()
	b, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/contact", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Test-IP", ip)
	res, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	buf := new(bytes.Buffer)
	buf.ReadFrom(res.Body)
	return res.StatusCode, buf.String()
}

func good() map[string]string {
	return map[string]string{"name": "Jane  Doe", "email": "jane@example.com", "subject": "Hello\nthere", "message": "  Line one\nLine two  "}
}

func TestContactMessageIsSentToSupport(t *testing.T) {
	app, got := setup(t)
	t.Setenv("CONTACT_FORM_TO", "")
	code, body := post(t, app, "1.1.1.1", good())
	if code != 200 || !strings.Contains(body, "Message sent") {
		t.Fatalf("send: %d %s", code, body)
	}
	if len(*got) != 1 {
		t.Fatalf("sent %d emails", len(*got))
	}
	m := (*got)[0]
	want := sent{"support@bitcoinhighschool.com", "Jane Doe", "jane@example.com", "Hello there", "Line one\nLine two"}
	if m != want {
		t.Fatalf("sent %+v, want %+v", m, want)
	}
	t.Setenv("CONTACT_FORM_TO", "other@example.org")
	post(t, app, "1.1.1.2", good())
	if (*got)[1].to != "other@example.org" {
		t.Fatalf("CONTACT_FORM_TO not used: %+v", (*got)[1])
	}
}

func TestContactMessageRejectsBadInput(t *testing.T) {
	app, got := setup(t)
	bad := map[string]func(map[string]string){
		"no name":      func(m map[string]string) { m["name"] = " " },
		"long name":    func(m map[string]string) { m["name"] = strings.Repeat("a", 101) },
		"bad email":    func(m map[string]string) { m["email"] = "not-an-email" },
		"named email":  func(m map[string]string) { m["email"] = "Evil <x@example.com>" },
		"two emails":   func(m map[string]string) { m["email"] = "a@example.com, b@example.com" },
		"no subject":   func(m map[string]string) { m["subject"] = "" },
		"no message":   func(m map[string]string) { m["message"] = "   " },
		"long message": func(m map[string]string) { m["message"] = strings.Repeat("x", 5001) },
	}
	for name, change := range bad {
		m := good()
		change(m)
		if code, _ := post(t, app, "2.2.2.2", m); code != 400 {
			t.Errorf("%s: got %d, want 400", name, code)
		}
	}
	if len(*got) != 0 {
		t.Fatalf("bad input was sent: %+v", *got)
	}
}

func TestContactMessageTrapsBots(t *testing.T) {
	app, got := setup(t)
	m := good()
	m["website"] = "http://spam.example"
	if code, _ := post(t, app, "3.3.3.3", m); code != 200 {
		t.Fatalf("bot got %d", code)
	}
	if len(*got) != 0 {
		t.Fatal("a bot's message was sent")
	}
}

func TestContactMessageLimits(t *testing.T) {
	app, got := setup(t)
	for i := 0; i < perIPPerHour; i++ {
		if code, body := post(t, app, "4.4.4.4", good()); code != 200 {
			t.Fatalf("message %d: %d %s", i+1, code, body)
		}
	}
	if code, _ := post(t, app, "4.4.4.4", good()); code != 429 {
		t.Fatalf("over the hourly limit: got %d", code)
	}
	if code, _ := post(t, app, "5.5.5.5", good()); code != 200 {
		t.Fatalf("another visitor should still get through: %d", code)
	}
	// daily cap across everyone
	limits.Lock()
	for len(limits.all) < perDay {
		limits.all = append(limits.all, time.Now())
	}
	limits.Unlock()
	if code, _ := post(t, app, "6.6.6.6", good()); code != 429 {
		t.Fatalf("over the daily cap: got %d", code)
	}
	if len(*got) != perIPPerHour+1 {
		t.Fatalf("sent %d, want %d", len(*got), perIPPerHour+1)
	}
}

func TestContactMessageSendFailure(t *testing.T) {
	app, _ := setup(t)
	send = func(to, name, email, subject, message string) error { return errors.New("resend down") }
	if code, body := post(t, app, "7.7.7.7", good()); code != 502 || !strings.Contains(body, "support@bitcoinhighschool.com") {
		t.Fatalf("send failure: %d %s", code, body)
	}
}

// The email body escapes what visitors type.
func TestContactMessageEmailEscapesHTML(t *testing.T) {
	html, err := pkg.RenderContactMessage("<b>Eve</b>", "eve@example.com", "Hi", "<script>alert(1)</script>")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(html, "<script>") || strings.Contains(html, "<b>Eve") || !strings.Contains(html, "&lt;script&gt;") {
		t.Fatalf("not escaped: %s", html)
	}
}
