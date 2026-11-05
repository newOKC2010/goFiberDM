package staffAuth

import (
	"log"
	"time"

	"github.com/gofiber/fiber/v2"

	authShared "dm_backend/src/controllers/auth/shared"
	service "dm_backend/src/controllers/auth/staff/service"
	utils "dm_backend/src/controllers/auth/staff/utils"
)

func VerifyOTP(c *fiber.Ctx) error {
	var body struct {
		Email string `json:"email"`
		OTP   string `json:"otp"`
	}
	if err := c.BodyParser(&body); err != nil || body.Email == "" || body.OTP == "" {
		return c.Status(400).JSON(utils.Response{Success: false, Message: "กรุณาระบุ email และ otp"})
	}

	staff, err := service.GetStaffByEmail(body.Email)
	if err != nil {
		return c.Status(404).JSON(utils.Response{Success: false, Message: "ไม่พบเจ้าหน้าที่"})
	}
	if !staff.IsActive {
		return c.Status(403).JSON(utils.Response{Success: false, Message: "บัญชีถูกระงับ"})
	}
	if staff.OtpCode == nil || staff.OtpExpiresAt == nil ||
		time.Now().After(*staff.OtpExpiresAt) || *staff.OtpCode != body.OTP {
		return c.Status(401).JSON(utils.Response{Success: false, Message: "รหัส OTP ไม่ถูกต้องหรือหมดอายุ"})
	}

	token, err := authShared.GenerateJWT(staff.ID, staff.Email, staff.Role)
	if err != nil {
		log.Printf("❌ GenerateJWT: %v", err)
		return c.Status(500).JSON(utils.Response{Success: false, Message: "ระบบขัดข้อง"})
	}

	if err := service.SaveToken(staff.ID, token); err != nil {
		log.Printf("❌ SaveToken: %v", err)
	}

	return c.JSON(utils.VerifyResponse{
		Success: true,
		Message: "เข้าสู่ระบบสำเร็จ",
		Token:   token,
		Role:    staff.Role,
	})
}
