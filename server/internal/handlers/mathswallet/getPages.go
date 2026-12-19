package mathswallet

import (
	"strings"

	"github.com/Tibz-Dankan/BiTE/internal/models"
	"github.com/gofiber/fiber/v2"
)

// GetPages lists Maths Wallets pages (titles only). Optional ?kind=WIKI|WALLET_INFO|FACTS
var GetPages = func(c *fiber.Ctx) error {
	kind := strings.ToUpper(strings.TrimSpace(c.Query("kind")))
	if kind != "" && !models.IsMathsWalletPageKind(kind) {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid kind! Use WIKI, WALLET_INFO or FACTS.")
	}

	page := models.MathsWalletPage{}
	pages, err := page.FindAll(kind)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "success",
		"message": "Pages fetched successfully!",
		"data":    pages,
	})
}
