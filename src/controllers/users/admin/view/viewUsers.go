package adminView

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	authShared "dm_backend/src/controllers/auth/shared"
	handler "dm_backend/src/controllers/users/admin/view/handler"
	service "dm_backend/src/controllers/users/admin/view/service"
	utils "dm_backend/src/controllers/users/admin/view/utils"
)

// View — admin ดูรายชื่อผู้ใช้ (ไม่รวมตัวเอง) กรอง name/role/status ได้
// GET /users?name=...&role=patient&status=true&limit=20&offset=0
func View(c *fiber.Ctx) error {
	claims, ok := c.Locals("claims").(*authShared.DMClaims)
	if !ok || claims == nil {
		return c.Status(401).JSON(utils.Response{Success: false, Message: "ไม่พบ token"})
	}

	f, msg := handler.ParseFilters(c.Query("name"), c.Query("role"), c.Query("status"))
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

	list, total, err := service.GetUsers(claims.ID, f)
	if err != nil {
		return c.Status(500).JSON(utils.Response{Success: false, Message: "ระบบขัดข้อง"})
	}
	if total == 0 {
		return c.Status(404).JSON(utils.Response{Success: false, Message: "ไม่พบข้อมูล"})
	}

	return c.JSON(utils.Response{Success: true, Total: total, Data: list})
}
