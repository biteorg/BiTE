package mathswallet

import (
	"errors"
	"regexp"
	"strings"

	"github.com/Tibz-Dankan/BiTE/internal/models"
	"github.com/gofiber/fiber/v2"
)

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

const maxBodyBytes = 200_000

func normaliseSlug(raw string) (string, error) {
	slug := strings.ToLower(strings.TrimSpace(raw))
	if len(slug) == 0 || len(slug) > 80 || !slugPattern.MatchString(slug) {
		return "", errors.New("Invalid slug! Use lowercase letters, numbers and single hyphens, e.g. caesar-cipher.")
	}
	return slug, nil
}

type putPageInput struct {
	Kind         string   `json:"kind"`
	Title        string   `json:"title"`
	Level        int      `json:"level"`
	BuildsOn     []string `json:"buildsOn"`
	BodyMarkdown string   `json:"bodyMarkdown"`
}

// PutPage creates or replaces a Maths Wallets page. Full admins only.
var PutPage = func(c *fiber.Ctx) error {
	slug, err := normaliseSlug(c.Params("slug"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	var input putPageInput
	if err := c.BodyParser(&input); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body!")
	}

	input.Kind = strings.ToUpper(strings.TrimSpace(input.Kind))
	input.Title = strings.TrimSpace(input.Title)

	if !models.IsMathsWalletPageKind(input.Kind) {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid kind! Use WIKI, WALLET_INFO or FACTS.")
	}
	if input.Title == "" || len(input.Title) > 200 {
		return fiber.NewError(fiber.StatusBadRequest, "Title is required (max 200 characters)!")
	}
	if input.Level < 0 || input.Level > 4 {
		return fiber.NewError(fiber.StatusBadRequest, "Level must be 0 (foundations) to 4!")
	}
	if len(input.BodyMarkdown) > maxBodyBytes {
		return fiber.NewError(fiber.StatusBadRequest, "Page body is too long!")
	}

	buildsOn := make([]string, 0, len(input.BuildsOn))
	for _, raw := range input.BuildsOn {
		s, err := normaliseSlug(raw)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "buildsOn: "+err.Error())
		}
		if s != slug {
			buildsOn = append(buildsOn, s)
		}
	}

	userID, _ := c.Locals("userID").(string)

	page := models.MathsWalletPage{}
	saved, err := page.Upsert(models.MathsWalletPage{
		Slug:            slug,
		Kind:            input.Kind,
		Title:           input.Title,
		Level:           input.Level,
		BuildsOn:        strings.Join(buildsOn, ","),
		BodyMarkdown:    input.BodyMarkdown,
		UpdatedByUserID: userID,
	})
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "success",
		"message": "Page saved successfully!",
		"data":    saved,
	})
}
