package handlers

import (
	"tuneslap/config"

	"github.com/gofiber/fiber/v2"
)

// RequireAuthEnabled refuses auth requests when AUTH_ENABLED is off
func RequireAuthEnabled(c *fiber.Ctx) error {
	if !config.IsAuthEnabled() {
		return SendErrorResponse(c, fiber.StatusForbidden, "Accounts are disabled on this server", nil)
	}
	return c.Next()
}
