package util

import "github.com/gofiber/fiber/v2"

const (
	CtxUserEmail    = "user_email"
	CtxUserID       = "user_id"
	CtxUserRole     = "user_role"
	CtxUserToken    = "user_token"
	CtxPerusahaanID = "perusahaan_id"
	CtxCabangID     = "cabang_id"
)

func GetCurrentUserEmail(c *fiber.Ctx) string {
	if v, ok := c.Locals(CtxUserEmail).(string); ok {
		return v
	}
	return ""
}

func GetCurrentUserID(c *fiber.Ctx) *uint64 {
	if v, ok := c.Locals(CtxUserID).(*uint64); ok {
		return v
	}
	return nil
}

func GetCurrentUserRole(c *fiber.Ctx) string {
	if v, ok := c.Locals(CtxUserRole).(string); ok {
		return v
	}
	return ""
}

func GetCurrentUserToken(c *fiber.Ctx) string {
	if v, ok := c.Locals(CtxUserToken).(string); ok {
		return v
	}
	return ""
}

func GetCurrentPerusahaanID(c *fiber.Ctx) *uint64 {
	if v, ok := c.Locals(CtxPerusahaanID).(*uint64); ok {
		return v
	}
	return nil
}

func GetCurrentCabangID(c *fiber.Ctx) *uint64 {
	if v, ok := c.Locals(CtxCabangID).(*uint64); ok {
		return v
	}
	return nil
}

func IsAuthenticated(c *fiber.Ctx) bool {
	return GetCurrentUserEmail(c) != ""
}

func HasRole(c *fiber.Ctx, role string) bool {
	return GetCurrentUserRole(c) == role
}
