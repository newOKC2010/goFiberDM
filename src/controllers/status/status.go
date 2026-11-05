package status

import (
	authShared "dm_backend/src/controllers/auth/shared"

	"github.com/gofiber/fiber/v2"
)

func CheckStatus(c *fiber.Ctx) error {
	claims := c.Locals("claims").(*authShared.DMClaims)
	return c.JSON(fiber.Map{
		"success": true,
		"user": fiber.Map{
			"id":    claims.ID,
			"email": claims.Email,
			"role":  claims.Role,
		},
	})
}
