package middleware

import (
	"github.com/gofiber/fiber/v2"
	"mitra-bengkel/internal/dto/response"
	"mitra-bengkel/internal/util"
)

func JwtRequired(roles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if !util.IsAuthenticated(c) {
			return c.Status(fiber.StatusUnauthorized).
				JSON(response.Error("JWT token required", "Unauthorized"))
		}

		if len(roles) > 0 {
			has := false
			for _, r := range roles {
				if util.HasRole(c, r) {
					has = true
					break
				}
			}
			if !has {
				return c.Status(fiber.StatusForbidden).
					JSON(response.Error("Insufficient permissions", "Forbidden"))
			}
		}

		return c.Next()
	}
}
