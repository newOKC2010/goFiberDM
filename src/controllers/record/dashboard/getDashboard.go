package dashboard

import (
	"github.com/gofiber/fiber/v2"

	handler "dm_backend/src/controllers/record/dashboard/handler"
	service "dm_backend/src/controllers/record/dashboard/service"
	utils "dm_backend/src/controllers/record/dashboard/utils"
)

// GET /dashboard — สรุปภาพรวม (hospital + admin)
func GetDashboard(c *fiber.Ctx) error {
	var q utils.QueryFilter
	if err := c.QueryParser(&q); err != nil {
		return c.Status(400).JSON(fiber.Map{"success": false, "message": "query params ไม่ถูกต้อง"})
	}
	if msg := handler.ValidateFilter(&q); msg != "" {
		return c.Status(400).JSON(fiber.Map{"success": false, "message": msg})
	}

	summary, err := service.GetSummary(q)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"success": false, "message": "ระบบขัดข้อง"})
	}
	bs, err := service.GetBloodSugar(q)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"success": false, "message": "ระบบขัดข้อง"})
	}
	bp, err := service.GetBP(q)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"success": false, "message": "ระบบขัดข้อง"})
	}
	trend, err := service.GetTrend(q)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"success": false, "message": "ระบบขัดข้อง"})
	}

	return c.JSON(utils.DashboardResponse{
		Success:    true,
		Message:    "ดึงข้อมูลสำเร็จ",
		Summary:    summary,
		BloodSugar: bs,
		BP:         bp,
		Trend:      trend,
	})
}
