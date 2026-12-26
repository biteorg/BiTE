package user

import (
	"regexp"

	"github.com/Tibz-Dankan/BiTE/internal/models"
	"github.com/gofiber/fiber/v2"
)

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F-]{36}$`)

// GetUserActivity returns one user's full activity for the full-admin
// per-person page: totals, last 30 days of visible time, recent events.
var GetUserActivity = func(c *fiber.Ctx) error {
	userID := c.Params("id")
	if !uuidPattern.MatchString(userID) {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid user id!")
	}

	userModel := models.User{}
	summary, err := userModel.FindUserActivity(userID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	if summary.ID == "" {
		return fiber.NewError(fiber.StatusNotFound, "User not found!")
	}
	days, err := userModel.FindUserActivityDays(userID, 30)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	timeline, err := userModel.FindUserActivityTimeline(userID, 100)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "success",
		"message": "User activity fetched successfully",
		"data": fiber.Map{
			"summary":  summary,
			"days":     days,
			"timeline": timeline,
		},
	})
}
