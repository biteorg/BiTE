package mathswallet

import (
	"github.com/Tibz-Dankan/BiTE/internal/models"
	"github.com/gofiber/fiber/v2"
)

// GetPage returns one Maths Wallets page with its Markdown body.
var GetPage = func(c *fiber.Ctx) error {
	slug, err := normaliseSlug(c.Params("slug"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	page := models.MathsWalletPage{}
	found, err := page.FindBySlug(slug)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	if found.ID == "" {
		return fiber.NewError(fiber.StatusNotFound, "Page not found!")
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "success",
		"message": "Page fetched successfully!",
		"data":    found,
	})
}
