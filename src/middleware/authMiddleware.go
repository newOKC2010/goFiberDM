package middleware

import (
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	authShared "dm_backend/src/controllers/auth/shared"
	conn "dm_backend/src/database"
)

// AuthGuard ตรวจ JWT + role + token ใน DB + is_active
// allowedRoles เช่น "patient", "staff", "admin"
func AuthGuard(allowedRoles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// 1. ดึง token
		auth := c.Get("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			return c.Status(401).JSON(fiber.Map{"success": false, "message": "ไม่พบ token"})
		}
		tokenStr := strings.TrimPrefix(auth, "Bearer ")

		// 2. validate JWT signature + expiry
		claims, err := authShared.ValidateJWT(tokenStr)
		if err != nil {
			return c.Status(401).JSON(fiber.Map{"success": false, "message": "token ไม่ถูกต้องหรือหมดอายุ"})
		}

		// 3. ตรวจ role
		allowed := false
		for _, r := range allowedRoles {
			if r == claims.Role {
				allowed = true
				break
			}
		}
		if !allowed {
			return c.Status(403).JSON(fiber.Map{"success": false, "message": "ไม่มีสิทธิ์เข้าถึง"})
		}

		// 4. ตรวจ token ใน DB (token ต้องตรงและยังไม่หมดอายุ)
		var exists bool
		if err := conn.DB.QueryRow(
			`SELECT EXISTS(SELECT 1 FROM dm_user_token
			 WHERE user_id=$1 AND token=$2 AND expires_at > $3)`,
			claims.ID, tokenStr, time.Now(),
		).Scan(&exists); err != nil || !exists {
			return c.Status(401).JSON(fiber.Map{"success": false, "message": "token หมดอายุหรือถูกยกเลิก"})
		}

		// 5. ตรวจ is_active
		var active bool
		if err := conn.DB.QueryRow(
			`SELECT is_active FROM dm_user WHERE id=$1`, claims.ID,
		).Scan(&active); err != nil || !active {
			return c.Status(403).JSON(fiber.Map{"success": false, "message": "บัญชีถูกระงับ"})
		}

		c.Locals("claims", claims)
		return c.Next()
	}
}
