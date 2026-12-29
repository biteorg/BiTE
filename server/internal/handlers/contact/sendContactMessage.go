package contact

import (
	"net/mail"
	"os"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/Tibz-Dankan/BiTE/internal/pkg"
	"github.com/gofiber/fiber/v2"
)

// The Contact page form. Each message is emailed (through Resend) to
// CONTACT_FORM_TO, by default support@bitcoinhighschool.com, which Cloudflare
// Email Routing forwards to the team's inbox. Reply-To is the visitor.

const (
	perIPPerHour = 5  // messages one visitor may send in an hour
	perDay       = 40 // all messages in 24 hours, to keep Resend's daily quota for site emails
)

// send is swapped in tests.
var send = func(to, name, email, subject, message string) error {
	e := pkg.Email{Recipient: to}
	return e.SendContactMessage(name, email, subject, message)
}

var limits = struct {
	sync.Mutex
	byIP map[string][]time.Time
	all  []time.Time
}{byIP: map[string][]time.Time{}}

func recipient() string {
	if to := strings.TrimSpace(os.Getenv("CONTACT_FORM_TO")); to != "" {
		return to
	}
	return "support@bitcoinhighschool.com"
}

func keepSince(ts []time.Time, since time.Time) []time.Time {
	out := ts[:0]
	for _, t := range ts {
		if t.After(since) {
			out = append(out, t)
		}
	}
	return out
}

// allow reserves a slot for ip, or says which limit was hit.
func allow(ip string, now time.Time) string {
	limits.Lock()
	defer limits.Unlock()
	limits.all = keepSince(limits.all, now.Add(-24*time.Hour))
	if len(limits.all) >= perDay {
		return "The contact form is busy today. Please email support@bitcoinhighschool.com instead."
	}
	mine := keepSince(limits.byIP[ip], now.Add(-time.Hour))
	if len(mine) >= perIPPerHour {
		limits.byIP[ip] = mine
		return "You've sent several messages already. Please wait an hour, or email support@bitcoinhighschool.com."
	}
	limits.byIP[ip] = append(mine, now)
	limits.all = append(limits.all, now)
	return ""
}

func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

type contactInput struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Subject string `json:"subject"`
	Message string `json:"message"`
	Website string `json:"website"` // hidden field: people leave it empty, spam bots fill it
}

// SendContactMessage emails a Contact page message to the support inbox.
// POST /api/v1/contact
var SendContactMessage = func(c *fiber.Ctx) error {
	in := contactInput{}
	if err := c.BodyParser(&in); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Please fill in the form.")
	}
	ok := fiber.Map{"status": "success", "message": "Message sent! We'll get back to you soon."}
	if strings.TrimSpace(in.Website) != "" {
		return c.JSON(ok) // a bot: pretend it worked, send nothing
	}

	name := oneLine(in.Name)
	subject := oneLine(in.Subject)
	message := strings.TrimSpace(in.Message)
	addr, err := mail.ParseAddress(strings.TrimSpace(in.Email))
	switch {
	case name == "" || utf8.RuneCountInString(name) > 100:
		return fiber.NewError(fiber.StatusBadRequest, "Please give your name (up to 100 characters).")
	case err != nil || addr.Name != "" || len(addr.Address) > 254:
		return fiber.NewError(fiber.StatusBadRequest, "Please give a valid email address so we can reply.")
	case subject == "" || utf8.RuneCountInString(subject) > 150:
		return fiber.NewError(fiber.StatusBadRequest, "Please give a subject (up to 150 characters).")
	case message == "" || utf8.RuneCountInString(message) > 5000:
		return fiber.NewError(fiber.StatusBadRequest, "Please write a message (up to 5,000 characters).")
	}

	ip, _ := c.Locals("clientIP").(string)
	if ip == "" {
		ip = c.IP()
	}
	if why := allow(ip, time.Now()); why != "" {
		return fiber.NewError(fiber.StatusTooManyRequests, why)
	}

	if err := send(recipient(), name, addr.Address, subject, message); err != nil {
		return fiber.NewError(fiber.StatusBadGateway, "Your message couldn't be sent just now. Please email support@bitcoinhighschool.com.")
	}
	return c.JSON(ok)
}
