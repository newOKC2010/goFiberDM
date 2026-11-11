package communityAdd

import (
	"github.com/gofiber/fiber/v2"

	authShared "dm_backend/src/controllers/auth/shared"
	threshold "dm_backend/src/controllers/alert/threshold"
	handler "dm_backend/src/controllers/record/community/add/handler"
	service "dm_backend/src/controllers/record/community/add/service"
	utils "dm_backend/src/controllers/record/community/add/utils"
)

// POST /record/community
// - ไม่ส่ง cid = บันทึกของตัวเอง
// - ส่ง cid = บันทึกให้คนอื่น (ตรวจว่าไม่ใช่ staff และไม่ใช่ patient)
func AddRecord(c *fiber.Ctx) error {
	claims := c.Locals("claims").(*authShared.DMClaims)

	var req utils.AddRecordRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(utils.Response{Success: false, Message: "ข้อมูลไม่ถูกต้อง"})
	}
	if msg := handler.ValidateAddRecord(&req); msg != "" {
		return c.Status(400).JSON(utils.Response{Success: false, Message: msg})
	}

	var patientCID string
	recorderType := "self"

	if req.CID == "" {
		// บันทึกของตัวเอง
		cid, err := service.GetStaffCID(claims.ID)
		if err != nil {
			return c.Status(500).JSON(utils.Response{Success: false, Message: "ระบบขัดข้อง"})
		}
		patientCID = cid
	} else {
		// บันทึกให้คนอื่น — ตรวจ CID
		isStaff, err := service.CIDExistsInStaff(req.CID)
		if err != nil {
			return c.Status(500).JSON(utils.Response{Success: false, Message: "ระบบขัดข้อง"})
		}
		if isStaff {
			return c.Status(400).JSON(utils.Response{Success: false, Message: "ไม่สามารถลงข้อมูลให้คนนี้ได้ เนื่องจากเป็นเจ้าหน้าที่"})
		}

		isPatient, err := service.CIDExistsInPatient(req.CID)
		if err != nil {
			return c.Status(500).JSON(utils.Response{Success: false, Message: "ระบบขัดข้อง"})
		}
		if isPatient {
			// ตรวจว่า patient ลงทะเบียนแล้วหรือยัง (มี email หรือไม่)
			hasEmail, err := service.PatientHasEmail(req.CID)
			if err != nil {
				return c.Status(500).JSON(utils.Response{Success: false, Message: "ระบบขัดข้อง"})
			}
			if hasEmail {
				return c.Status(400).JSON(utils.Response{Success: false, Message: "ไม่สามารถลงข้อมูลให้คนนี้ได้ เนื่องจากเจ้าตัวสามารถลงเองได้"})
			}
			// มี CID แต่ยังไม่ได้ลงทะเบียน (email = NULL) → บันทึกได้
		} else {
			// CID ไม่มีในระบบเลย → validate patient info แล้วสร้าง patient row
			if msg := handler.ValidatePatientInfo(&req); msg != "" {
				return c.Status(400).JSON(utils.Response{Success: false, Message: msg})
			}
			if err := service.InsertPatientInfo(req.CID, req.FirstName, req.LastName, req.Gender, req.BirthDate, req.Phone, req.Age); err != nil {
				return c.Status(500).JSON(utils.Response{Success: false, Message: "ระบบขัดข้อง"})
			}
		}

		patientCID = req.CID
		recorderType = claims.Role // 'community' | 'hospital' | 'admin'
	}

	id, err := service.AddRecord(claims.ID, patientCID, recorderType, req)
	if err != nil {
		return c.Status(500).JSON(utils.Response{Success: false, Message: "บันทึกไม่สำเร็จ"})
	}

	// ตรวจค่าเกินเกณฑ์ — ส่ง alert async
	threshold.Notify(threshold.AlertInfo{
		PatientCID:   patientCID,
		BloodSugar:   req.BloodSugar,
		Systolic:     req.Systolic,
		Diastolic:    req.Diastolic,
		RecordedAt:   func() string { if req.RecordedAt != nil { return *req.RecordedAt }; return "ไม่ระบุ" }(),
		RecorderName: claims.Email,
	})

	return c.Status(201).JSON(utils.Response{Success: true, Message: "บันทึกสำเร็จ", ID: id})
}
