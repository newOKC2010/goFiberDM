package registerPatient

import (
	"strings"

	"github.com/gofiber/fiber/v2"

	handler "dm_backend/src/controllers/auth/register/patient/handler"
	service "dm_backend/src/controllers/auth/register/patient/service"
	utils "dm_backend/src/controllers/auth/register/patient/utils"
)

func Register(c *fiber.Ctx) error {
	var req utils.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(utils.Response{Success: false, Message: "ข้อมูลไม่ถูกต้อง"})
	}

	req.FirstName = strings.TrimSpace(req.FirstName)
	req.LastName = strings.TrimSpace(req.LastName)
	req.Email = strings.TrimSpace(req.Email)
	req.CID = strings.TrimSpace(req.CID)

	// required
	if req.FirstName == "" || req.LastName == "" {
		return c.Status(400).JSON(utils.Response{Success: false, Message: "กรุณาระบุชื่อ-นามสกุล"})
	}

	// validate format (ส่วน logic อยู่ใน handler/)
	if msg := handler.ValidateEmail(req.Email); msg != "" {
		return c.Status(400).JSON(utils.Response{Success: false, Message: msg})
	}
	if msg := handler.ValidateGender(req.Gender); msg != "" {
		return c.Status(400).JSON(utils.Response{Success: false, Message: msg})
	}
	if msg := handler.ValidateCID(req.CID); msg != "" {
		return c.Status(400).JSON(utils.Response{Success: false, Message: msg})
	}
	if msg := handler.ValidateBirthDate(req.BirthDate); msg != "" {
		return c.Status(400).JSON(utils.Response{Success: false, Message: msg})
	}
	if msg := handler.ValidateAge(req.Age); msg != "" {
		return c.Status(400).JSON(utils.Response{Success: false, Message: msg})
	}
	if msg := handler.ValidatePhone(req.Phone); msg != "" {
		return c.Status(400).JSON(utils.Response{Success: false, Message: msg})
	}

	// ตรวจ email ซ้ำ (ทั้ง dm_patient และ dm_staff)
	if exists, err := service.EmailExists(req.Email, req.CID); err != nil {
		return c.Status(500).JSON(utils.Response{Success: false, Message: "ระบบขัดข้อง"})
	} else if exists {
		return c.Status(409).JSON(utils.Response{Success: false, Message: "email นี้ถูกใช้งานแล้ว"})
	}

	// ตรวจ CID — แยก 3 กรณี
	cidResult, err := service.CheckCID(req.CID)
	if err != nil {
		return c.Status(500).JSON(utils.Response{Success: false, Message: "ระบบขัดข้อง"})
	}
	if cidResult.InStaff {
		return c.Status(409).JSON(utils.Response{Success: false, Message: "เลขบัตรประชาชนนี้ถูกใช้งานแล้ว"})
	}
	if cidResult.InPatientFull {
		return c.Status(409).JSON(utils.Response{Success: false, Message: "เลขบัตรประชาชนนี้ถูกใช้งานแล้ว"})
	}

	if cidResult.InPatientNoCID {
		// CID มีอยู่แล้ว (staff เคยลงข้อมูลให้) → UPDATE
		if err := service.UpdatePatient(req); err != nil {
			return c.Status(500).JSON(utils.Response{Success: false, Message: "ลงทะเบียนไม่สำเร็จ"})
		}
	} else {
		// CID ไม่มีในระบบ → INSERT ใหม่
		if err := service.CreatePatient(req); err != nil {
			return c.Status(500).JSON(utils.Response{Success: false, Message: "ลงทะเบียนไม่สำเร็จ"})
		}
	}

	return c.Status(201).JSON(utils.Response{Success: true, Message: "ลงทะเบียนสำเร็จ"})
}
