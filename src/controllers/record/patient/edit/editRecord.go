package patientEdit

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	authShared "dm_backend/src/controllers/auth/shared"
	handler "dm_backend/src/controllers/record/patient/edit/handler"
	service "dm_backend/src/controllers/record/patient/edit/service"
	utils "dm_backend/src/controllers/record/patient/edit/utils"
)

// PATCH /record/patient/:id — แก้ไขข้อมูลของตัวเอง (patient เท่านั้น)
func EditRecord(c *fiber.Ctx) error {
	claims := c.Locals("claims").(*authShared.DMClaims)

	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id <= 0 {
		return c.Status(400).JSON(utils.Response{Success: false, Message: "id ไม่ถูกต้อง"})
	}

	var req utils.EditRecordRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(utils.Response{Success: false, Message: "ข้อมูลไม่ถูกต้อง"})
	}

	if msg := handler.ValidateEditRecord(&req); msg != "" {
		return c.Status(400).JSON(utils.Response{Success: false, Message: msg})
	}

	patientCID, err := service.GetPatientCID(claims.ID)
	if err != nil {
		return c.Status(500).JSON(utils.Response{Success: false, Message: "ระบบขัดข้อง"})
	}

	found, err := service.EditRecord(id, patientCID, req)
	if err != nil {
		if err.Error() == "forbidden" {
			return c.Status(403).JSON(utils.Response{Success: false, Message: "ไม่มีสิทธิ์แก้ไขข้อมูลนี้"})
		}
		return c.Status(500).JSON(utils.Response{Success: false, Message: "ระบบขัดข้อง"})
	}
	if !found {
		return c.Status(404).JSON(utils.Response{Success: false, Message: "ไม่พบข้อมูลที่ต้องการแก้ไข"})
	}

	return c.JSON(utils.Response{Success: true, Message: "แก้ไขสำเร็จ"})
}
