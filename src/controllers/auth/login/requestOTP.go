package login

import (
	"log"
	"strings"

	"github.com/gofiber/fiber/v2"

	authShared "dm_backend/src/controllers/auth/shared"
	emailAlert "dm_backend/src/controllers/alert/email"
	mophAlert "dm_backend/src/controllers/alert/moph"
	service "dm_backend/src/controllers/auth/login/service"
	utils "dm_backend/src/controllers/auth/login/utils"
)

func RequestOTP(c *fiber.Ctx) error {
	var req utils.OTPRequest
	if err := c.BodyParser(&req); err != nil || strings.TrimSpace(req.Email) == "" {
		return c.Status(400).JSON(utils.Response{Success: false, Message: "กรุณาระบุ email"})
	}

	account, err := service.FindByEmail(req.Email)
	if err != nil {
		return c.Status(404).JSON(utils.Response{Success: false, Message: "ไม่พบบัญชีในระบบ"})
	}
	if !account.IsActive {
		return c.Status(403).JSON(utils.Response{Success: false, Message: "บัญชีถูกระงับหรือรอการอนุมัติ"})
	}

	otp, err := authShared.GenerateOTP()
	if err != nil {
		log.Printf("❌ GenerateOTP: %v", err)
		return c.Status(500).JSON(utils.Response{Success: false, Message: "ระบบขัดข้อง"})
	}

	if err := service.SaveOTP(account.TableName, req.Email, otp); err != nil {
		log.Printf("❌ SaveOTP: %v", err)
		return c.Status(500).JSON(utils.Response{Success: false, Message: "ระบบขัดข้อง"})
	}

	fullName := account.FirstName + " " + account.LastName
	go emailAlert.SendOTPEmail(req.Email, otp, fullName)
	if account.CID != nil && *account.CID != "" {
		go mophAlert.SendMophOTP(*account.CID, otp, fullName)
	}

	return c.JSON(utils.Response{Success: true, Message: "ส่งรหัส OTP ไปยัง email เรียบร้อย"})
}
