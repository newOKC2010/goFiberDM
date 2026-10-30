package patientAuth

import (
	"log"

	"github.com/gofiber/fiber/v2"

	authShared "dm_backend/src/controllers/auth/shared"
	service "dm_backend/src/controllers/auth/patient/service"
	utils "dm_backend/src/controllers/auth/patient/utils"
	mophAlert "dm_backend/src/controllers/alert/moph"
)

func RequestOTP(c *fiber.Ctx) error {
	var body struct {
		CID string `json:"cid"`
	}
	if err := c.BodyParser(&body); err != nil || len(body.CID) != 13 {
		return c.Status(400).JSON(utils.Response{Success: false, Message: "กรุณาระบุ cid 13 หลัก"})
	}

	patient, err := service.GetPatientByCID(body.CID)
	if err != nil {
		return c.Status(404).JSON(utils.Response{Success: false, Message: "ไม่พบข้อมูลผู้ป่วยในระบบ"})
	}
	if !patient.IsActive {
		return c.Status(403).JSON(utils.Response{Success: false, Message: "บัญชีถูกระงับ"})
	}

	otp, err := authShared.GenerateOTP()
	if err != nil {
		log.Printf("❌ GenerateOTP: %v", err)
		return c.Status(500).JSON(utils.Response{Success: false, Message: "ระบบขัดข้อง"})
	}

	if err := service.SaveOTP(body.CID, otp); err != nil {
		log.Printf("❌ SaveOTP: %v", err)
		return c.Status(500).JSON(utils.Response{Success: false, Message: "ระบบขัดข้อง"})
	}

	fullName := patient.FirstName + " " + patient.LastName
	go mophAlert.SendMophOTP(body.CID, otp, fullName)

	return c.JSON(utils.Response{Success: true, Message: "ส่งรหัส OTP ไปยัง LINE หมอพร้อมเรียบร้อย"})
}
