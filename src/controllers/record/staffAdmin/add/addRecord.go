package staffAdd

import (
	"github.com/gofiber/fiber/v2"

	thresholdAlert "dm_backend/src/controllers/alert/threshold"
	authShared "dm_backend/src/controllers/auth/shared"
	handler "dm_backend/src/controllers/record/staffAdmin/add/handler"
	service "dm_backend/src/controllers/record/staffAdmin/add/service"
	utils "dm_backend/src/controllers/record/staffAdmin/add/utils"
)

// Add — staff/admin บันทึกข้อมูลสุขภาพให้ผู้ป่วย (เฉพาะ role=patient + active)
// POST /record/staff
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

	patient, err := service.FindPatientByCID(req.CID)
	if err != nil {
		return c.Status(500).JSON(utils.Response{Success: false, Message: "ระบบขัดข้อง"})
	}
	if patient == nil {
		return c.Status(404).JSON(utils.Response{Success: false, Message: "ไม่พบผู้ป่วย cid นี้ กรุณาตรวจสอบข้อมูล หรือลงทะเบียนผู้ป่วยก่อน"})
	}
	if patient.Role != "patient" || !patient.IsActive {
		return c.Status(403).JSON(utils.Response{Success: false, Message: "เพิ่มข้อมูลได้เฉพาะที่เป็นผู้ป่วยเท่านั้น"})
	}

	recAt, err := service.Insert(patient.ID, claims.ID, req)
	if err != nil {
		return c.Status(500).JSON(utils.Response{Success: false, Message: "บันทึกไม่สำเร็จ"})
	}

	// ค่าเกินเกณฑ์ → แจ้ง admin (UserID=ผู้ป่วย, RecorderID=staff ที่กรอก)
	thresholdAlert.Notify(thresholdAlert.AlertInfo{
		UserID:     patient.ID,
		RecorderID: claims.ID,
		BloodSugar: req.BloodSugar,
		MealTiming: req.MealTiming,
		Systolic:   req.Systolic,
		Diastolic:  req.Diastolic,
		RecordedAt: recAt,
	})

	return c.Status(201).JSON(utils.Response{Success: true, Message: "บันทึกข้อมูลสำเร็จ"})
}
