package mathswallet

import (
	"github.com/Tibz-Dankan/BiTE/internal/models"
	"github.com/gofiber/fiber/v2"
)

// AgreeWallet records that the user read and accepted the wallet's maths facts.
var AgreeWallet = func(c *fiber.Ctx) error {
	userID, _ := c.Locals("userID").(string)
	slug, err := normaliseSlug(c.Params("slug"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	wallet := models.MathsWallet{}
	agreement := models.MathsWalletAgreement{}

	found, err := wallet.FindBySlug(slug)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	if found.ID == "" {
		return fiber.NewError(fiber.StatusNotFound, "Wallet not found!")
	}
	if err := agreement.Agree(userID, found.ID); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "success",
		"message": "Maths facts accepted. Good luck!",
		"data":    nil,
	})
}
