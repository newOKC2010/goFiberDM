package register

import (
	"log"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	emailAlert "dm_backend/src/controllers/alert/email"
	mophAlert "dm_backend/src/controllers/alert/moph"
	handler "dm_backend/src/controllers/auth/register/handler"
	service "dm_backend/src/controllers/auth/register/service"
	utils "dm_backend/src/controllers/auth/register/utils"
	authShared "dm_backend/src/controllers/auth/shared"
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

	if row != nil {
		// cid มีอยู่และมี email แล้ว → ซ้ำทั้งคู่ reject
		if row.Email != nil && *row.Email != "" {
			return c.Status(409).JSON(utils.Response{Success: false, Message: "เลขบัตรประชาชนนี้ถูกใช้งานแล้ว"})
		}
		// cid ซ้ำ + email ว่าง (staff เคยลงให้) → เช็ค identity ด้วย birth_date ก่อน claim
		var bd string
		if row.BirthDate != nil {
			bd = row.BirthDate.Format("2006-01-02")
		}
		if bd != req.BirthDate {
			return c.Status(400).JSON(utils.Response{Success: false, Message: "ข้อมูลไม่ตรงกับที่มีในระบบ กรุณาติดต่อเจ้าหน้าที่"})
		}

		// claim + ใส่ email → ต้องยืนยัน OTP ก่อน (ส่ง form เดิม + otp)
		if req.Email != "" {
			if req.OTP == "" {
				otp, err := authShared.GenerateOTP()
				if err != nil {
					return c.Status(500).JSON(utils.Response{Success: false, Message: "ระบบขัดข้อง"})
				}
				if err := service.SaveOTPByID(row.ID, otp); err != nil {
					return c.Status(500).JSON(utils.Response{Success: false, Message: "ระบบขัดข้อง"})
				}
				fullName := req.FirstName + " " + req.LastName
				go emailAlert.SendRegisterOTPEmail(req.Email, otp, fullName)
				go mophAlert.SendMophOTP(req.CID, otp, fullName)
				return c.JSON(utils.Response{Success: true, RequireOTP: true, Message: "ส่งรหัส OTP ไปยัง email แล้ว กรุณายืนยัน"})
			}
			if row.OtpCode == nil || *row.OtpCode != req.OTP ||
				row.OtpExpiresAt == nil || time.Now().After(*row.OtpExpiresAt) {
				return c.Status(401).JSON(utils.Response{Success: false, Message: "รหัส OTP ไม่ถูกต้องหรือหมดอายุ"})
			}
		}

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
