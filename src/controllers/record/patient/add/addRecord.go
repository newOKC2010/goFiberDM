package patientAdd

import (
	"github.com/gofiber/fiber/v2"

	authShared "dm_backend/src/controllers/auth/shared"
	threshold "dm_backend/src/controllers/alert/threshold"
	handler "dm_backend/src/controllers/record/patient/add/handler"
	service "dm_backend/src/controllers/record/patient/add/service"
	utils "dm_backend/src/controllers/record/patient/add/utils"
)

// POST /record/patient — บันทึกข้อมูลตัวเอง (patient เท่านั้น)
func AddRecord(c *fiber.Ctx) error {
	claims := c.Locals("claims").(*authShared.DMClaims)

	var req utils.AddRecordRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(utils.Response{Success: false, Message: "ข้อมูลไม่ถูกต้อง"})
	}

	if msg := handler.ValidateAddRecord(&req); msg != "" {
		return c.Status(400).JSON(utils.Response{Success: false, Message: msg})
	}

	cid, err := service.GetPatientCID(claims.ID)
	if err != nil {
		return c.Status(500).JSON(utils.Response{Success: false, Message: "ระบบขัดข้อง"})
	}

	id, err := service.AddRecord(cid, req)
	if err != nil {
		return c.Status(500).JSON(utils.Response{Success: false, Message: "บันทึกไม่สำเร็จ"})
	}

	// ตรวจค่าเกินเกณฑ์ — ส่ง alert async
	threshold.Notify(threshold.AlertInfo{
		PatientCID:   cid,
		BloodSugar:   req.BloodSugar,
		Systolic:     req.Systolic,
		Diastolic:    req.Diastolic,
		RecordedAt:   func() string { if req.RecordedAt != nil { return *req.RecordedAt }; return "ไม่ระบุ" }(),
		RecorderName: claims.Email,
	})

	return c.Status(201).JSON(utils.Response{Success: true, Message: "บันทึกสำเร็จ", ID: id})
}
