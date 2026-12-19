package mathswallet

import (
	"github.com/Tibz-Dankan/BiTE/internal/models"
	"github.com/gofiber/fiber/v2"
)

// GetWallets lists all wallets with this user's agreement/crack status.
var GetWallets = func(c *fiber.Ctx) error {
	userID, _ := c.Locals("userID").(string)
	wallet := models.MathsWallet{}
	agreement := models.MathsWalletAgreement{}

	wallets, err := wallet.FindAll()
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	agreed, err := agreement.AgreedWalletIDs(userID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	views := make([]walletView, 0, len(wallets))
	for _, w := range wallets {
		views = append(views, toView(w, userID, agreed))
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "success",
		"message": "Wallets fetched successfully!",
		"data":    views,
	})
}

// GetWallet returns one wallet with this user's agreement/crack status.
var GetWallet = func(c *fiber.Ctx) error {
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
	agreed, err := agreement.AgreedWalletIDs(userID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "success",
		"message": "Wallet fetched successfully!",
		"data":    toView(found, userID, agreed),
	})
}
