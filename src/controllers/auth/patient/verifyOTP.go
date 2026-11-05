package patientAuth

import (
	"log"
	"time"

	"github.com/gofiber/fiber/v2"

	authShared "dm_backend/src/controllers/auth/shared"
	service "dm_backend/src/controllers/auth/patient/service"
	utils "dm_backend/src/controllers/auth/patient/utils"
)

func VerifyOTP(c *fiber.Ctx) error {
	var body struct {
		Email string `json:"email"`
		OTP   string `json:"otp"`
	}
	if err := c.BodyParser(&body); err != nil || body.Email == "" || body.OTP == "" {
		return c.Status(400).JSON(utils.Response{Success: false, Message: "กรุณาระบุ email และ otp"})
	}

	patient, err := service.GetPatientByEmail(body.Email)
	if err != nil {
		return c.Status(404).JSON(utils.Response{Success: false, Message: "ไม่พบผู้ป่วย"})
	}
	if !patient.IsActive {
		return c.Status(403).JSON(utils.Response{Success: false, Message: "บัญชีถูกระงับ"})
	}
	if patient.OtpCode == nil || patient.OtpExpiresAt == nil ||
		time.Now().After(*patient.OtpExpiresAt) || *patient.OtpCode != body.OTP {
		return c.Status(401).JSON(utils.Response{Success: false, Message: "รหัส OTP ไม่ถูกต้องหรือหมดอายุ"})
	}

	token, err := authShared.GenerateJWT(patient.ID, patient.Email, "patient")
	if err != nil {
		log.Printf("❌ GenerateJWT: %v", err)
		return c.Status(500).JSON(utils.Response{Success: false, Message: "ระบบขัดข้อง"})
	}

	if err := service.SaveToken(patient.ID, token); err != nil {
		log.Printf("❌ SaveToken: %v", err)
	}

	return c.JSON(utils.VerifyResponse{
		Success: true,
		Message: "เข้าสู่ระบบสำเร็จ",
		Token:   token,
		Role:    "patient",
	})
}
