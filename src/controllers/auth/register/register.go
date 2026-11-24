package register

import (
	"log"
	"strings"

	"github.com/gofiber/fiber/v2"

	emailAlert "dm_backend/src/controllers/alert/email"
	mophAlert "dm_backend/src/controllers/alert/moph"
	handler "dm_backend/src/controllers/auth/register/handler"
	service "dm_backend/src/controllers/auth/register/service"
	utils "dm_backend/src/controllers/auth/register/utils"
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
	req.Phone = strings.TrimSpace(req.Phone)

	if req.FirstName == "" || req.LastName == "" {
		return c.Status(400).JSON(utils.Response{Success: false, Message: "กรุณาระบุชื่อ-นามสกุล"})
	}
	if msg := handler.ValidateRole(req.Role); msg != "" {
		return c.Status(400).JSON(utils.Response{Success: false, Message: msg})
	}
	if msg := handler.ValidateEmail(req.Email); msg != "" {
		return c.Status(400).JSON(utils.Response{Success: false, Message: msg})
	}
	if msg := handler.ValidateGender(req.Gender); msg != "" {
		return c.Status(400).JSON(utils.Response{Success: false, Message: msg})
	}
	if msg := handler.ValidateCID(req.CID); msg != "" {
		return c.Status(400).JSON(utils.Response{Success: false, Message: msg})
	}
	if msg := handler.ValidateBirthDate(req.BirthDate); msg != "" {
		return c.Status(400).JSON(utils.Response{Success: false, Message: msg})
	}
	req.BirthDate = handler.ToISODate(req.BirthDate)
	if msg := handler.ValidatePhone(req.Phone); msg != "" {
		return c.Status(400).JSON(utils.Response{Success: false, Message: msg})
	}

	// email ซ้ำ → reject (email คือ login identity)
	if req.Email != "" {
		if exists, err := service.EmailExists(req.Email); err != nil {
			return c.Status(500).JSON(utils.Response{Success: false, Message: "ระบบขัดข้อง"})
		} else if exists {
			return c.Status(409).JSON(utils.Response{Success: false, Message: "email นี้ถูกใช้งานแล้ว"})
		}
	}

	// patient ใช้งานได้ทันที, staff รอ admin อนุมัติ
	isActive := req.Role == "patient"

	// ตรวจ cid
	row, err := service.FindByCID(req.CID)
	if err != nil {
		return c.Status(500).JSON(utils.Response{Success: false, Message: "ระบบขัดข้อง"})
	}

	// เบอร์โทรซ้ำกับ user อื่น → reject (ยกเว้น row ตัวเองตอน update)
	var excludeID int64
	if row != nil {
		excludeID = row.ID
	}
	if exists, err := service.PhoneExists(req.Phone, excludeID); err != nil {
		return c.Status(500).JSON(utils.Response{Success: false, Message: "ระบบขัดข้อง"})
	} else if exists {
		return c.Status(409).JSON(utils.Response{Success: false, Message: "เบอร์โทรนี้ถูกใช้งานแล้ว"})
	}

	if row != nil {
		// cid มีอยู่และมี email แล้ว → ซ้ำทั้งคู่ reject
		if row.Email != nil && *row.Email != "" {
			return c.Status(409).JSON(utils.Response{Success: false, Message: "เลขบัตรประชาชนนี้ถูกใช้งานแล้ว"})
		}
		// cid ซ้ำอย่างเดียว แต่ email ว่าง → update email ที่ row นั้น
		if err := service.UpdateUser(row.ID, req, isActive); err != nil {
			return c.Status(500).JSON(utils.Response{Success: false, Message: "ลงทะเบียนไม่สำเร็จ"})
		}
	} else if err := service.CreateUser(req, isActive); err != nil {
		return c.Status(500).JSON(utils.Response{Success: false, Message: "ลงทะเบียนไม่สำเร็จ"})
	}

	// แจ้ง admin ทุกคน (email + LINE) — รันเป็น goroutine ไม่ block response
	go notifyAdmins(req.FirstName+" "+req.LastName, req.Role)

	if !isActive {
		return c.Status(201).JSON(utils.Response{Success: true, Message: "ลงทะเบียนสำเร็จ รอการอนุมัติจากผู้ดูแลระบบ"})
	}
	return c.Status(201).JSON(utils.Response{Success: true, Message: "ลงทะเบียนสำเร็จ"})
}

func notifyAdmins(fullName, role string) {
	admins, err := service.GetAdmins()
	if err != nil || len(admins) == 0 {
		log.Printf("[register] ไม่พบ admin ที่ active: %v", err)
		return
	}
	var cids []string
	for _, a := range admins {
		if err := emailAlert.SendUserRegisterAlert(a.Email, fullName, role); err != nil {
			log.Printf("[register] email → %s: %v", a.Email, err)
		}
		if a.CID != "" {
			cids = append(cids, a.CID)
		}
	}
	if len(cids) > 0 {
		mophAlert.SendMophUserRegister(cids, fullName, role)
	}
}
