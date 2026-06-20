package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"mitra-bengkel/internal/util"
)

func JwtAuth() fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			return c.Next()
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")

		// Logout bersifat stateless (client membuang token) — tidak ada lagi
		// blacklist server-side yang bisa salah-tolak token segar.
		claims, err := util.ParseToken(token)
		if err != nil {
			return c.Next()
		}

		email, _ := claims["sub"].(string)
		if email == "" {
			return c.Next()
		}

		c.Locals(util.CtxUserEmail, email)
		c.Locals(util.CtxUserToken, token)
		if v, ok := claims["role"].(string); ok {
			c.Locals(util.CtxUserRole, v)
		}
		if uid := util.ExtractUserID(token); uid != nil {
			c.Locals(util.CtxUserID, uid)
		}
		if pid := util.ExtractPerusahaanID(token); pid != nil {
			c.Locals(util.CtxPerusahaanID, pid)
		}
		if cid := util.ExtractCabangID(token); cid != nil {
			c.Locals(util.CtxCabangID, cid)
		}

		return c.Next()
	}
}
