package patientView

import (
	"github.com/gofiber/fiber/v2"

	authShared "dm_backend/src/controllers/auth/shared"
	handler "dm_backend/src/controllers/record/patient/view/handler"
	service "dm_backend/src/controllers/record/patient/view/service"
	utils "dm_backend/src/controllers/record/patient/view/utils"
)

// GET /record/patient — ดูประวัติตัวเอง (patient เท่านั้น)
func GetRecord(c *fiber.Ctx) error {
	claims := c.Locals("claims").(*authShared.DMClaims)

	var q utils.GetRecordQuery
	if err := c.QueryParser(&q); err != nil {
		return c.Status(400).JSON(fiber.Map{"success": false, "message": "query params ไม่ถูกต้อง"})
	}
	handler.SetDefaultPagination(&q)

	list, total, err := service.GetRecordByPatientID(claims.ID, q.Page, q.Limit)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"success": false, "message": "ระบบขัดข้อง"})
	}
	if list == nil {
		list = []utils.RecordItem{}
	}

	return c.JSON(utils.GetRecordResponse{
		Success: true,
		Message: "ดึงข้อมูลสำเร็จ",
		Data:    list,
		Total:   total,
	})
}
