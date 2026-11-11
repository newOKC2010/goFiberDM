package registerStaff

import (
	"log"
	"strings"

	"github.com/gofiber/fiber/v2"

	adminService "dm_backend/src/controllers/auth/admin/service"
	emailAlert "dm_backend/src/controllers/alert/email"
	mophAlert "dm_backend/src/controllers/alert/moph"
	handler "dm_backend/src/controllers/auth/register/staff/handler"
	service "dm_backend/src/controllers/auth/register/staff/service"
	utils "dm_backend/src/controllers/auth/register/staff/utils"
)

func Register(c *fiber.Ctx) error {
	var req utils.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(utils.Response{Success: false, Message: "ข้อมูลไม่ถูกต้อง"})
	}

	req.FirstName = strings.TrimSpace(req.FirstName)
	req.LastName = strings.TrimSpace(req.LastName)
	req.Email = strings.TrimSpace(req.Email)
	req.CID = strings.TrimSpace(req.CID)
	req.FacilityCode = strings.TrimSpace(req.FacilityCode)
	req.FacilityName = strings.TrimSpace(req.FacilityName)

	if req.FirstName == "" || req.LastName == "" {
		return c.Status(400).JSON(utils.Response{Success: false, Message: "กรุณาระบุชื่อ-นามสกุล"})
	}
	if req.FacilityCode == "" || req.FacilityName == "" {
		return c.Status(400).JSON(utils.Response{Success: false, Message: "กรุณาระบุรหัสและชื่อสถานพยาบาล"})
	}
	if msg := handler.ValidateEmail(req.Email); msg != "" {
		return c.Status(400).JSON(utils.Response{Success: false, Message: msg})
	}
	if msg := handler.ValidateCID(req.CID); msg != "" {
		return c.Status(400).JSON(utils.Response{Success: false, Message: msg})
	}

	if exists, err := service.EmailExists(req.Email, req.CID); err != nil {
		return c.Status(500).JSON(utils.Response{Success: false, Message: "ระบบขัดข้อง"})
	} else if exists {
		return c.Status(409).JSON(utils.Response{Success: false, Message: "email นี้ถูกใช้งานแล้ว"})
	}
	role := handler.ResolveRole(req.FacilityCode)

	// ตรวจ CID ใน dm_staff — active = ซ้ำ, inactive = staff เดิมสมัครกลับมา (อัพเดท row เดิม)
	var existingStaffID int64
	if req.CID != "" {
		status, err := service.CheckStaffCID(req.CID)
		if err != nil {
			return c.Status(500).JSON(utils.Response{Success: false, Message: "ระบบขัดข้อง"})
		}
		if status.Exists && status.IsActive {
			return c.Status(409).JSON(utils.Response{Success: false, Message: "เลขบัตรประชาชนนี้ถูกใช้งานแล้ว"})
		}
		if status.Exists && !status.IsActive {
			existingStaffID = status.StaffID
		}
	}

	if existingStaffID > 0 {
		if err := service.ReRegisterStaff(existingStaffID, req, role); err != nil {
			return c.Status(500).JSON(utils.Response{Success: false, Message: "ลงทะเบียนไม่สำเร็จ"})
		}
	} else if err := service.CreateStaff(req, role); err != nil {
		return c.Status(500).JSON(utils.Response{Success: false, Message: "ลงทะเบียนไม่สำเร็จ"})
	}

	// แจ้งเตือน hospital admin ทุกคน (background)
	go notifyAdmins(req.FirstName+" "+req.LastName, req.FacilityName, role)

	return c.Status(201).JSON(fiber.Map{
		"success": true,
		"message": "ลงทะเบียนสำเร็จ รอการอนุมัติจากผู้ดูแลระบบ",
		"role":    role,
	})
}

func notifyAdmins(staffName, facilityName, role string) {
	log.Printf("[notifyAdmins] เริ่มส่ง alert สำหรับ staff: %s (%s)", staffName, facilityName)

	admins, err := adminService.GetHospitalAdmins()
	if err != nil {
		log.Printf("[notifyAdmins] ❌ GetHospitalAdmins error: %v", err)
		return
	}
	log.Printf("[notifyAdmins] พบ hospital admin ที่ is_active=true: %d คน", len(admins))
	if len(admins) == 0 {
		log.Printf("[notifyAdmins] ⚠️ ไม่มี admin ที่ active — ไม่ส่ง alert")
		return
	}

	var adminCIDs []string
	for _, a := range admins {
		log.Printf("[notifyAdmins] → ส่ง email ไปยัง: %s", a.Email)
		if err := emailAlert.SendStaffRegisterAlert(a.Email, staffName, facilityName, role); err != nil {
			log.Printf("[notifyAdmins] ❌ ส่ง email ไปยัง %s ล้มเหลว: %v", a.Email, err)
		} else {
			log.Printf("[notifyAdmins] ✅ ส่ง email ไปยัง %s สำเร็จ", a.Email)
		}
		if a.CID != nil && *a.CID != "" {
			adminCIDs = append(adminCIDs, *a.CID)
		} else {
			log.Printf("[notifyAdmins] ⚠️ admin %s ไม่มี CID — ข้าม MOPH", a.Email)
		}
	}
	if len(adminCIDs) > 0 {
		log.Printf("[notifyAdmins] → ส่ง MOPH LINE ไปยัง CID: %v", adminCIDs)
		res := mophAlert.SendMophStaffRegister(adminCIDs, staffName, facilityName, role)
		log.Printf("[notifyAdmins] MOPH result: %d - %s", res.MessageCode, res.Message)
	}
}
