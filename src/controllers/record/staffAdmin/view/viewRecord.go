package staffView

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	authShared "dm_backend/src/controllers/auth/shared"
	handler "dm_backend/src/controllers/record/staffAdmin/view/handler"
	service "dm_backend/src/controllers/record/staffAdmin/view/service"
	utils "dm_backend/src/controllers/record/staffAdmin/view/utils"
)

// View — ดู record ทั้งหมดทุก user ไม่จำกัด role
// GET /record/staff?cid=...&name=...&date_from=...&meal_timing=...&limit=20&offset=0
func View(c *fiber.Ctx) error {
	return view(c, false)
}

// ViewMine — ดูเฉพาะ record ที่ตัวเองเป็นคนบันทึก
// GET /record/staff/mine (filter เหมือน View)
func ViewMine(c *fiber.Ctx) error {
	return view(c, true)
}

// ViewPatients — รายชื่อผู้ป่วยที่ใช้งาน (ตัวเลือกในฟอร์มบันทึก)
// GET /record/staff/patients
func ViewPatients(c *fiber.Ctx) error {
	list, err := service.GetActivePatients()
	if err != nil {
		return c.Status(500).JSON(utils.PatientsResponse{Success: false})
	}
	return c.JSON(utils.PatientsResponse{Success: true, Patients: list})
}

func view(c *fiber.Ctx, mineOnly bool) error {
	claims, ok := c.Locals("claims").(*authShared.DMClaims)
	if !ok || claims == nil {
		return c.Status(401).JSON(utils.Response{Success: false})
	}

	f, msg := handler.ParseFilters(
		c.Query("cid"), c.Query("name"),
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

	list, total, err := service.GetRecords(f, mineOnly, claims.ID)
	if err != nil {
		return c.Status(500).JSON(utils.Response{Success: false})
	}
	if total == 0 {
		return c.Status(404).JSON(utils.Response{Success: false, Message: "ไม่พบข้อมูล"})
	}

	return c.JSON(utils.Response{Success: true, Total: total, Data: list})
}
