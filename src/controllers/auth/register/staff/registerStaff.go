package registerStaff

import (
	"strings"

	"github.com/gofiber/fiber/v2"

	handler "dm_backend/src/controllers/auth/register/staff/handler"
	service "dm_backend/src/controllers/auth/register/staff/service"
	utils "dm_backend/src/controllers/auth/register/staff/utils"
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
	req.FacilityCode = strings.TrimSpace(req.FacilityCode)
	req.FacilityName = strings.TrimSpace(req.FacilityName)

	// required
	if req.FirstName == "" || req.LastName == "" {
		return c.Status(400).JSON(utils.Response{Success: false, Message: "กรุณาระบุชื่อ-นามสกุล"})
	}
	if req.FacilityCode == "" || req.FacilityName == "" {
		return c.Status(400).JSON(utils.Response{Success: false, Message: "กรุณาระบุรหัสและชื่อสถานพยาบาล"})
	}

	// format
	if msg := handler.ValidateEmail(req.Email); msg != "" {
		return c.Status(400).JSON(utils.Response{Success: false, Message: msg})
	}
	if msg := handler.ValidateCID(req.CID); msg != "" {
		return c.Status(400).JSON(utils.Response{Success: false, Message: msg})
	}

	// ตรวจซ้ำ
	if exists, err := service.EmailExists(req.Email); err != nil {
		return c.Status(500).JSON(utils.Response{Success: false, Message: "ระบบขัดข้อง"})
	} else if exists {
		return c.Status(409).JSON(utils.Response{Success: false, Message: "email นี้ถูกใช้งานแล้ว"})
	}
	if req.CID != "" {
		if exists, err := service.CIDExists(req.CID); err != nil {
			return c.Status(500).JSON(utils.Response{Success: false, Message: "ระบบขัดข้อง"})
		} else if exists {
			return c.Status(409).JSON(utils.Response{Success: false, Message: "เลขบัตรประชาชนนี้ถูกใช้งานแล้ว"})
		}
	}

	// กำหนด role จาก facility_code
	role := handler.ResolveRole(req.FacilityCode)

	if err := service.CreateStaff(req, role); err != nil {
		return c.Status(500).JSON(utils.Response{Success: false, Message: "ลงทะเบียนไม่สำเร็จ"})
	}

	return c.Status(201).JSON(fiber.Map{
		"success": true,
		"message": "ลงทะเบียนสำเร็จ รอการอนุมัติจากผู้ดูแลระบบ",
		"role":    role,
	})
}
