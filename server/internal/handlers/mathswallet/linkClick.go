package mathswallet

import (
	"strings"

	"github.com/Tibz-Dankan/BiTE/internal/models"
	"github.com/gofiber/fiber/v2"
)

// PostLinkClick counts a click on an outside learning link in Maths Wallets.
var PostLinkClick = func(c *fiber.Ctx) error {
	userID, _ := c.Locals("userID").(string)
	var body struct {
		Href     string `json:"href"`
		PageSlug string `json:"pageSlug"`
	}
	if err := c.BodyParser(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body!")
	}
	href := strings.TrimSpace(body.Href)
	if len(href) > 500 || !(strings.HasPrefix(href, "https://") || strings.HasPrefix(href, "http://")) {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid link!")
	}
	slug := ""
	if body.PageSlug != "" {
		if s, err := normaliseSlug(body.PageSlug); err == nil {
			slug = s
		}
	}
	click := models.MathsWalletLinkClick{}
	if err := click.Create(models.MathsWalletLinkClick{UserID: userID, Href: href, PageSlug: slug}); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// AdminGetAnalytics returns Maths Wallets numbers for the admin dashboard.
var AdminGetAnalytics = func(c *fiber.Ctx) error {
	click := models.MathsWalletLinkClick{}
	siteTime := models.SiteTime{}
	now := timeNow()

	stats, err := click.Stats(now)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	top, err := click.TopLinks(5)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	times, err := siteTime.Totals(now)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "success",
		"message": "Maths Wallets analytics fetched successfully!",
		"data": fiber.Map{
			"stats":        stats,
			"topLinks":     top,
			"secondsSpent": times.MathsWalletsSeconds,
		},
	})
}
