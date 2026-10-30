package middleware

import (
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	authShared "dm_backend/src/controllers/auth/shared"
	conn "dm_backend/src/database/connection"
)

// AuthGuard ตรวจ JWT + role + token ใน DB + is_active
// allowedRoles เช่น "patient", "community", "hospital"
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
		if err := verifyTokenInDB(claims.ID, claims.Role, tokenStr); err != nil {
			return c.Status(401).JSON(fiber.Map{"success": false, "message": "token หมดอายุหรือถูกยกเลิก"})
		}

		// 5. ตรวจ is_active
		if err := verifyIsActive(claims.ID, claims.Role); err != nil {
			return c.Status(403).JSON(fiber.Map{"success": false, "message": "บัญชีถูกระงับ"})
		}

		c.Locals("claims", claims)
		return c.Next()
	}
}

func verifyTokenInDB(id int64, role, token string) error {
	var exists bool
	var query string
	if role == "patient" {
		query = `SELECT EXISTS(SELECT 1 FROM dm_patient_token
		          WHERE patient_id=$1 AND token=$2 AND expires_at > $3)`
	} else {
		query = `SELECT EXISTS(SELECT 1 FROM dm_staff_token
		          WHERE staff_id=$1 AND token=$2 AND expires_at > $3)`
	}
	err := conn.DB.QueryRow(query, id, token, time.Now()).Scan(&exists)
	if err != nil || !exists {
		return fiber.ErrUnauthorized
	}
	return nil
}

func verifyIsActive(id int64, role string) error {
	var active bool
	var query string
	if role == "patient" {
		query = `SELECT is_active FROM dm_patient WHERE id=$1`
	} else {
		query = `SELECT is_active FROM dm_staff WHERE id=$1`
	}
	err := conn.DB.QueryRow(query, id).Scan(&active)
	if err != nil || !active {
		return fiber.ErrForbidden
	}
	return nil
}
