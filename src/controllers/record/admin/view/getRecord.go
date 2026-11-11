package adminView

import (
	"github.com/gofiber/fiber/v2"

	service "dm_backend/src/controllers/record/admin/view/service"
	utils "dm_backend/src/controllers/record/admin/view/utils"
)

// GET /admin/record — admin เห็นทุก record
func GetAllRecord(c *fiber.Ctx) error {
	var q utils.GetRecordQuery
	if err := c.QueryParser(&q); err != nil {
		return c.Status(400).JSON(fiber.Map{"success": false, "message": "query params ไม่ถูกต้อง"})
	}
	if q.Page <= 0 {
		q.Page = 1
	}
	if q.Limit <= 0 {
		q.Limit = 10
	}

	list, total, err := service.GetAllRecords(q)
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
