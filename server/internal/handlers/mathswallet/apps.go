package mathswallet

import (
	"os"
	"regexp"
	"strings"

	"github.com/Tibz-Dankan/BiTE/internal/models"
	"github.com/gofiber/fiber/v2"
)

// The Android wallet apps are optional: every wallet works on the website
// and earns the same sats there. Each app opens one wallet, at
// /app/<app> on BitcoinHighSchool.com, and the player signs in inside it.
//
// MATHS_WALLETS_APK_BASE_URL is where the APK files live, for example a
// GitHub release. Unset, the download buttons stay hidden.

var lightningApps = map[string]bool{"hub": true, "seed": true, "lattice": true, "hash": true}

var appName = regexp.MustCompile(`^[a-z0-9-]{1,60}$`)

func apkBaseURL() string {
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("MATHS_WALLETS_APK_BASE_URL")), "/")
	if !strings.HasPrefix(base, "https://") {
		return ""
	}
	return base
}

// ApkFileName is the file each app's APK is published as.
func ApkFileName(app string) string { return "maths-wallet-" + app + ".apk" }

// GetWalletApps says whether the Android apps can be downloaded.
// GET /api/v1/mathswallet/apps
var GetWalletApps = func(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"status": "success", "data": fiber.Map{"enabled": apkBaseURL() != ""}})
}

// DownloadWalletApp counts a download and gives the APK's address.
// POST /api/v1/mathswallet/apps/:app/download
var DownloadWalletApp = func(c *fiber.Ctx) error {
	base := apkBaseURL()
	if base == "" {
		return fiber.NewError(fiber.StatusNotFound, "The Android apps aren't available yet. Every wallet works here on the website.")
	}
	app := strings.ToLower(c.Params("app"))
	if !appName.MatchString(app) {
		return fiber.NewError(fiber.StatusNotFound, "There is no app for that wallet.")
	}
	if !lightningApps[app] {
		w := models.MathsWallet{}
		found, err := w.FindBySlug(app)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}
		if found.ID == "" {
			return fiber.NewError(fiber.StatusNotFound, "There is no app for that wallet.")
		}
	}
	userID, _ := c.Locals("userID").(string)
	if userID == "" {
		return fiber.NewError(fiber.StatusUnauthorized, "Sign in first.")
	}
	if err := models.RecordAppDownload(userID, app); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"status": "success", "data": fiber.Map{"url": base + "/" + ApkFileName(app)}})
}
