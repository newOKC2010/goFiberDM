package admin

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	emailAlert "dm_backend/src/controllers/alert/email"
	mophAlert "dm_backend/src/controllers/alert/moph"
	adminHandler "dm_backend/src/controllers/auth/admin/handler"
	service "dm_backend/src/controllers/auth/admin/service"
	utils "dm_backend/src/controllers/auth/admin/utils"
)

// GET /admin/staff/pending?page=1&limit=10&search=
func GetPendingStaff(c *fiber.Ctx) error {
	var q utils.GetPendingQuery
	if err := c.QueryParser(&q); err != nil {
		return c.Status(400).JSON(utils.Response{Success: false, Message: "query params ไม่ถูกต้อง"})
	}
	adminHandler.SetDefaultPagination(&q)

	list, total, err := service.GetPendingStaff(q.Page, q.Limit, q.Search)
	if err != nil {
		return c.Status(500).JSON(utils.Response{Success: false, Message: "ระบบขัดข้อง"})
	}
	if list == nil {
		list = []utils.StaffPending{}
	}

	return c.JSON(utils.GetPendingResponse{
		Success: true,
		Message: "ดึงข้อมูลสำเร็จ",
		Data:    list,
		Total:   total,
	})
}

// PATCH /admin/staff/:id/status
func UpdateStaffStatus(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id <= 0 {
		return c.Status(400).JSON(utils.Response{Success: false, Message: "id ไม่ถูกต้อง"})
	}

	var req utils.UpdateStatusRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(utils.Response{Success: false, Message: "ข้อมูลไม่ถูกต้อง"})
	}

	// ดึงข้อมูล staff ก่อน update (เพื่อส่ง alert)
	staffInfo, err := service.GetStaffByID(id)
	if err != nil {
		return c.Status(404).JSON(utils.Response{Success: false, Message: "ไม่พบเจ้าหน้าที่"})
	}

	found, err := service.UpdateStaffStatus(id, req.IsActive)
	if err != nil {
		return c.Status(500).JSON(utils.Response{Success: false, Message: "ระบบขัดข้อง"})
	}
	if !found {
		return c.Status(404).JSON(utils.Response{Success: false, Message: "ไม่พบเจ้าหน้าที่"})
	}

	// แจ้งเตือน staff เมื่ออนุมัติ (background)
	if req.IsActive {
		// ถ้า CID นี้เคยเป็น patient → ปิด account patient เดิม (ย้ายสถานะ)
		if err := service.MigratePatientToStaff(id); err != nil {
			return c.Status(500).JSON(utils.Response{Success: false, Message: "อนุมัติสำเร็จ แต่ปิดบัญชีผู้ป่วยเดิมไม่สำเร็จ"})
		}

		fullName := staffInfo.FirstName + " " + staffInfo.LastName
		go emailAlert.SendStaffApprovedAlert(staffInfo.Email, fullName)
		if staffInfo.CID != nil && *staffInfo.CID != "" {
			go mophAlert.SendMophStaffApproved(*staffInfo.CID, fullName)
		}
	}

	msg := "ปฏิเสธบัญชีเรียบร้อย"
	if req.IsActive {
		msg = "อนุมัติบัญชีเรียบร้อย"
	}
	return c.JSON(utils.Response{Success: true, Message: msg})
}
