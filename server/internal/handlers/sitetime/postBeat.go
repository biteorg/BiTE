package sitetime

import (
	"regexp"
	"strings"
	"time"

	"github.com/Tibz-Dankan/BiTE/internal/models"
	"github.com/gofiber/fiber/v2"
)

var visitorIDPattern = regexp.MustCompile(`^[0-9a-fA-F-]{16,64}$`)

// PostBeat records 30 seconds of visible time on the site for this browser.
// Works signed in or not (SetUserInRequest puts the "unknown" user's ID
// there for visitors, which is stored as no user).
var PostBeat = func(c *fiber.Ctx) error {
	var body struct {
		VisitorID string `json:"visitorId"`
		Path      string `json:"path"`
	}
	if err := c.BodyParser(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body!")
	}
	body.VisitorID = strings.TrimSpace(body.VisitorID)
	if !visitorIDPattern.MatchString(body.VisitorID) {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid visitorId!")
	}
	if len(body.Path) > 300 {
		body.Path = body.Path[:300]
	}

	var userID *string
	if id, ok := c.Locals("userID").(string); ok && id != "" {
		unknown := models.User{}
		if u, err := unknown.FindUnknown(); err == nil && u.ID != id {
			userID = &id
		}
	}

	siteTime := models.SiteTime{}
	if err := siteTime.AddBeat(body.VisitorID, userID, models.SiteTimeArea(body.Path), time.Now()); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.SendStatus(fiber.StatusNoContent)
}
