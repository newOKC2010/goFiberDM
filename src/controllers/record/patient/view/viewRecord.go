package patientView

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	authShared "dm_backend/src/controllers/auth/shared"
	handler "dm_backend/src/controllers/record/patient/view/handler"
	service "dm_backend/src/controllers/record/patient/view/service"
	utils "dm_backend/src/controllers/record/patient/view/utils"
)

// View — patient ดูบันทึกสุขภาพของตัวเอง
// GET /record/patient?limit=20&offset=0&date_from=01-11-2026&date_to=30-11-2026&time_from=06:00&time_to=12:00&meal_timing=before_meal
func View(c *fiber.Ctx) error {
	claims, ok := c.Locals("claims").(*authShared.DMClaims)
	if !ok || claims == nil {
		return c.Status(401).JSON(utils.Response{Success: false})
	}

	f, msg := handler.ParseFilters(
		c.Query("date_from"), c.Query("date_to"),
		c.Query("time_from"), c.Query("time_to"),
		c.Query("meal_timing"),
	)
	if msg != "" {
		return c.Status(400).JSON(utils.Response{Success: false, Message: msg})
	}

	f.Limit, _ = strconv.Atoi(c.Query("limit", "20"))
	f.Offset, _ = strconv.Atoi(c.Query("offset", "0"))
	if f.Limit <= 0 || f.Limit > 100 {
		f.Limit = 20
	}
	if f.Offset < 0 {
		f.Offset = 0
	}

	list, total, err := service.GetRecords(claims.ID, f)
	if err != nil {
		return c.Status(500).JSON(utils.Response{Success: false})
	}
	if total == 0 {
		return c.Status(404).JSON(utils.Response{Success: false, Message: "ไม่พบข้อมูล"})
	}

	return c.JSON(utils.Response{Success: true, Total: total, Data: list})
}
