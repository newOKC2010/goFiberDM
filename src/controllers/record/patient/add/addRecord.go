package patientAdd

import (
	"github.com/gofiber/fiber/v2"

	thresholdAlert "dm_backend/src/controllers/alert/threshold"
	authShared "dm_backend/src/controllers/auth/shared"
	handler "dm_backend/src/controllers/record/patient/add/handler"
	service "dm_backend/src/controllers/record/patient/add/service"
	utils "dm_backend/src/controllers/record/patient/add/utils"
)

// Add — patient บันทึกข้อมูลสุขภาพของตัวเอง
// POST /record/patient
func Add(c *fiber.Ctx) error {
	claims, ok := c.Locals("claims").(*authShared.DMClaims)
	if !ok || claims == nil {
		return c.Status(401).JSON(utils.Response{Success: false, Message: "ไม่พบ token"})
	}

	var req utils.AddRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(utils.Response{Success: false, Message: "ข้อมูลไม่ถูกต้อง"})
	}

	if msg := handler.Validate(req); msg != "" {
		return c.Status(400).JSON(utils.Response{Success: false, Message: msg})
	}

	recAt, err := service.Insert(claims.ID, req)
	if err != nil {
		return c.Status(500).JSON(utils.Response{Success: false, Message: "บันทึกไม่สำเร็จ"})
	}

	// ค่าเกินเกณฑ์ → แจ้ง staff/admin ทาง email + LINE (goroutine ไม่ block)
	thresholdAlert.Notify(thresholdAlert.AlertInfo{
		UserID:     claims.ID,
		BloodSugar: req.BloodSugar,
		MealTiming: req.MealTiming,
		Systolic:   req.Systolic,
		Diastolic:  req.Diastolic,
		RecordedAt: recAt,
	})

	return c.Status(201).JSON(utils.Response{Success: true, Message: "บันทึกข้อมูลสำเร็จ"})
}
