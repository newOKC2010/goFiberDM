package usersCreate

import (
	"strings"

	"github.com/gofiber/fiber/v2"

	handler "dm_backend/src/controllers/users/create/handler"
	service "dm_backend/src/controllers/users/create/service"
	utils "dm_backend/src/controllers/users/create/utils"
)

// Create — staff/admin ลงทะเบียนผู้ป่วย (role=patient, is_active=true, ไม่แจ้ง admin)
func Create(c *fiber.Ctx) error {
	var req utils.CreateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(utils.Response{Success: false, Message: "ข้อมูลไม่ถูกต้อง"})
	}

	req.FirstName = strings.TrimSpace(req.FirstName)
	req.LastName = strings.TrimSpace(req.LastName)
	req.Email = strings.TrimSpace(req.Email)
	req.CID = strings.TrimSpace(req.CID)
	req.Phone = strings.TrimSpace(req.Phone)

	if req.FirstName == "" || req.LastName == "" {
		return c.Status(400).JSON(utils.Response{Success: false, Message: "กรุณาระบุชื่อ-นามสกุล"})
	}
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
	req.BirthDate = handler.ToISODate(req.BirthDate)
	if msg := handler.ValidatePhone(req.Phone); msg != "" {
		return c.Status(400).JSON(utils.Response{Success: false, Message: msg})
	}

	// email ซ้ำ → reject (เฉพาะตอนที่ใส่มา)
	if req.Email != "" {
		if exists, err := service.EmailExists(req.Email); err != nil {
			return c.Status(500).JSON(utils.Response{Success: false, Message: "ระบบขัดข้อง"})
		} else if exists {
			return c.Status(409).JSON(utils.Response{Success: false, Message: "email นี้ถูกใช้งานแล้ว"})
		}
	}

	// ตรวจ cid
	row, err := service.FindByCID(req.CID)
	if err != nil {
		return c.Status(500).JSON(utils.Response{Success: false, Message: "ระบบขัดข้อง"})
	}

	// cid มีอยู่แล้ว → reject เสมอ (staff ไม่ควรทับข้อมูลคนอื่นเงียบ ๆ)
	if row != nil {
		return c.Status(409).JSON(utils.Response{Success: false, Message: "เลขบัตรประชาชนนี้ถูกใช้งานแล้ว"})
	}
	if err := service.CreatePatient(req); err != nil {
		return c.Status(500).JSON(utils.Response{Success: false, Message: "เพิ่มข้อมูลไม่สำเร็จ"})
	}

	return c.Status(201).JSON(utils.Response{Success: true, Message: "เพิ่มข้อมูลผู้ป่วยสำเร็จ"})
}
