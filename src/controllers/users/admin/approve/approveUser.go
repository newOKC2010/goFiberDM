package adminApprove

import (
	"strings"

	"github.com/gofiber/fiber/v2"

	emailAlert "dm_backend/src/controllers/alert/email"
	mophAlert "dm_backend/src/controllers/alert/moph"
	authShared "dm_backend/src/controllers/auth/shared"
	handler "dm_backend/src/controllers/users/admin/approve/handler"
	service "dm_backend/src/controllers/users/admin/approve/service"
	utils "dm_backend/src/controllers/users/admin/approve/utils"
)

// Approve — admin เปลี่ยนสถานะผู้ใช้ (แก้ตัวเองไม่ได้)
// PATCH /users/:id  body: {"is_active": true|false}
func Approve(c *fiber.Ctx) error {
	claims, ok := c.Locals("claims").(*authShared.DMClaims)
	if !ok || claims == nil {
		return c.Status(401).JSON(utils.Response{Success: false, Message: "ไม่พบ token"})
	}
	userID, ok := handler.ParseID(c.Params("id"))
	if !ok {
		return c.Status(400).JSON(utils.Response{Success: false, Message: "id ไม่ถูกต้อง"})
	}
	if userID == claims.ID {
		return c.Status(403).JSON(utils.Response{Success: false, Message: "แก้สถานะตัวเองไม่ได้"})
	}

	var req utils.ApproveRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(utils.Response{Success: false, Message: "ข้อมูลไม่ถูกต้อง"})
	}
	if msg := handler.Validate(&req); msg != "" {
		return c.Status(400).JSON(utils.Response{Success: false, Message: msg})
	}

	found, name, email, cid, err := service.UpdateUser(claims.ID, userID, req)
	if err == service.ErrAdminTarget {
		return c.Status(403).JSON(utils.Response{Success: false, Message: "ไม่สามารถเปลี่ยน role ของ admin ได้"})
	}
	if err != nil {
		return c.Status(500).JSON(utils.Response{Success: false, Message: "ระบบขัดข้อง"})
	}
	if !found {
		return c.Status(404).JSON(utils.Response{Success: false, Message: "ไม่พบผู้ใช้"})
	}

	var parts []string
	if req.IsActive != nil {
		if *req.IsActive {
			parts = append(parts, "เปิดใช้งาน")
			go func() {
				emailAlert.SendStaffApprovedAlert(email, name)
				mophAlert.SendMophStaffApproved(cid, name)
			}()
		} else {
			parts = append(parts, "ระงับใช้งาน")
			go func() {
				emailAlert.SendStaffSuspendedAlert(email, name)
				mophAlert.SendMophStaffSuspended(cid, name)
			}()
		}
	}
	if req.Role != "" {
		parts = append(parts, "เปลี่ยน role เป็น "+req.Role)
	}
	return c.JSON(utils.Response{Success: true, Message: strings.Join(parts, " และ") + " " + name + " แล้ว"})
}
