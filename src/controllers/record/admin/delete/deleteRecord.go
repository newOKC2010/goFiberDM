package adminDelete

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	authShared "dm_backend/src/controllers/auth/shared"
	service "dm_backend/src/controllers/record/admin/delete/service"
	utils "dm_backend/src/controllers/record/admin/delete/utils"
)

// DELETE /record/:id — soft delete (admin เท่านั้น)
func DeleteRecord(c *fiber.Ctx) error {
	claims := c.Locals("claims").(*authShared.DMClaims)

	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id <= 0 {
		return c.Status(400).JSON(utils.Response{Success: false, Message: "id ไม่ถูกต้อง"})
	}

	found, err := service.SoftDeleteRecord(id, claims.ID)
	if err != nil {
		return c.Status(500).JSON(utils.Response{Success: false, Message: "ระบบขัดข้อง"})
	}
	if !found {
		return c.Status(404).JSON(utils.Response{Success: false, Message: "ไม่พบข้อมูล หรือถูกลบไปแล้ว"})
	}

	return c.JSON(utils.Response{Success: true, Message: "ลบข้อมูลสำเร็จ"})
}
