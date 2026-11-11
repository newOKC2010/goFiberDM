package communityView

import (
	"github.com/gofiber/fiber/v2"

	authShared "dm_backend/src/controllers/auth/shared"
	handler "dm_backend/src/controllers/record/community/view/handler"
	service "dm_backend/src/controllers/record/community/view/service"
	utils "dm_backend/src/controllers/record/community/view/utils"
)

// GET /record/community — เห็นแค่ของตัวเอง (ทุก role เหมือนกัน)
func GetRecord(c *fiber.Ctx) error {
	claims := c.Locals("claims").(*authShared.DMClaims)

	var q utils.GetRecordQuery
	if err := c.QueryParser(&q); err != nil {
		return c.Status(400).JSON(fiber.Map{"success": false, "message": "query params ไม่ถูกต้อง"})
	}
	handler.SetDefaultPagination(&q)
	if msg := handler.ValidateQuery(&q); msg != "" {
		return c.Status(400).JSON(fiber.Map{"success": false, "message": msg})
	}

	staffCID, err := service.GetStaffCID(claims.ID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"success": false, "message": "ระบบขัดข้อง"})
	}

	list, total, err := service.GetRecordByStaffID(claims.ID, staffCID, q)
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
