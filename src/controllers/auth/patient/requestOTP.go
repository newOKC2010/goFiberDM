package patientAuth

import (
	"log"

	"github.com/gofiber/fiber/v2"

	authShared "dm_backend/src/controllers/auth/shared"
	emailAlert "dm_backend/src/controllers/alert/email"
	mophAlert "dm_backend/src/controllers/alert/moph"
	service "dm_backend/src/controllers/auth/patient/service"
	utils "dm_backend/src/controllers/auth/patient/utils"
)

func RequestOTP(c *fiber.Ctx) error {
	var body struct {
		Email string `json:"email"`
	}
	if err := c.BodyParser(&body); err != nil || body.Email == "" {
		return c.Status(400).JSON(utils.Response{Success: false, Message: "กรุณาระบุ email"})
	}

	patient, err := service.GetPatientByEmail(body.Email)
	if err != nil {
		return c.Status(404).JSON(utils.Response{Success: false, Message: "ไม่พบผู้ป่วยในระบบ"})
	}
	if !patient.IsActive {
		return c.Status(403).JSON(utils.Response{Success: false, Message: "บัญชีถูกระงับ"})
	}

	otp, err := authShared.GenerateOTP()
	if err != nil {
		log.Printf("❌ GenerateOTP: %v", err)
		return c.Status(500).JSON(utils.Response{Success: false, Message: "ระบบขัดข้อง"})
	}

	if err := service.SaveOTP(body.Email, otp); err != nil {
		log.Printf("❌ SaveOTP: %v", err)
		return c.Status(500).JSON(utils.Response{Success: false, Message: "ระบบขัดข้อง"})
	}

	fullName := patient.FirstName + " " + patient.LastName

	// ส่งทั้ง email และ LINE MOPH (ถ้ามี CID)
	go emailAlert.SendOTPEmail(body.Email, otp, fullName)
	if patient.CID != nil && *patient.CID != "" {
		go mophAlert.SendMophOTP(*patient.CID, otp, fullName)
	}

	return c.JSON(utils.Response{Success: true, Message: "ส่งรหัส OTP ไปยัง email และ LINE หมอพร้อมเรียบร้อย"})
}
