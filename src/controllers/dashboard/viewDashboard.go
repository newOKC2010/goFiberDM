package dashboard

import (
	"log"
	"strconv"

	"github.com/gofiber/fiber/v2"

	handler "dm_backend/src/controllers/dashboard/handler"
	service "dm_backend/src/controllers/dashboard/service"
	utils "dm_backend/src/controllers/dashboard/utils"
)

// View — admin ดู dashboard: การ์ดสรุป + ค่าผิดปกติล่าสุด + แนวโน้มรายวัน
// GET /dashboard?date_from=DD-MM-YYYY&date_to=DD-MM-YYYY&limit=10
func View(c *fiber.Ctx) error {
	from, to, msg := handler.ParseRange(c.Query("date_from"), c.Query("date_to"))
	if msg != "" {
		return c.Status(400).JSON(utils.Response{Success: false, Message: msg})
	}
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	if limit <= 0 || limit > 50 {
		limit = 10
	}

	summary, err := service.GetSummary()
	if err == nil {
		var res = utils.Response{Success: true, Summary: summary}
		if res.Abnormal, err = service.GetAbnormal(limit); err == nil {
			if res.Trend, err = service.GetTrend(from, to); err == nil {
				return c.JSON(res)
			}
		}
	}
	log.Printf("[dashboard] error: %v", err)
	return c.Status(500).JSON(utils.Response{Success: false, Message: "ระบบขัดข้อง"})
}
