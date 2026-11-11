package communityAddHandler

import (
	"strings"
	"time"
	utils "dm_backend/src/controllers/record/community/add/utils"
)

// ValidatePatientInfo ใช้เมื่อ CID ส่งมาและยังไม่มีในระบบ
func ValidatePatientInfo(req *utils.AddRecordRequest) string {
	req.FirstName = strings.TrimSpace(req.FirstName)
	req.LastName  = strings.TrimSpace(req.LastName)
	req.Gender    = strings.TrimSpace(req.Gender)
	req.BirthDate = strings.TrimSpace(req.BirthDate)
	req.Phone     = strings.TrimSpace(req.Phone)

	if req.FirstName == "" { return "กรุณาระบุชื่อ" }
	if req.LastName  == "" { return "กรุณาระบุนามสกุล" }
	if req.Gender != "ชาย" && req.Gender != "หญิง" { return "เพศต้องเป็น ชาย หรือ หญิง" }
	if req.BirthDate == "" {
		return "กรุณาระบุวันเกิด"
	}
	if _, err := time.Parse("2006-01-02", req.BirthDate); err != nil {
		return "วันเกิดรูปแบบไม่ถูกต้อง (YYYY-MM-DD)"
	}
	if req.Age <= 0 || req.Age > 150 { return "อายุต้องอยู่ระหว่าง 1-150 ปี" }
	if req.Phone == "" { return "กรุณาระบุเบอร์โทรศัพท์" }
	if len(req.Phone) > 10 { return "เบอร์โทรศัพท์ต้องไม่เกิน 10 หลัก" }
	return ""
}

func ValidateAddRecord(req *utils.AddRecordRequest) string {
	req.CID = strings.TrimSpace(req.CID)
	if req.CID != "" && len(req.CID) != 13 {
		return "เลขบัตรประชาชนต้องมี 13 หลัก"
	}
	hasBloodSugar := req.BloodSugar != nil
	hasBP := req.Systolic != nil && req.Diastolic != nil
	if !hasBloodSugar && !hasBP {
		return "กรุณาระบุ blood_sugar หรือ systolic และ diastolic อย่างน้อยหนึ่งอย่าง"
	}
	if hasBloodSugar && *req.BloodSugar <= 0 {
		return "blood_sugar ต้องมากกว่า 0"
	}
	if req.Systolic != nil && *req.Systolic <= 0 { return "systolic ต้องมากกว่า 0" }
	if req.Diastolic != nil && *req.Diastolic <= 0 { return "diastolic ต้องมากกว่า 0" }
	if req.Pulse != nil && *req.Pulse <= 0 { return "pulse ต้องมากกว่า 0" }
	if req.MealTiming != nil {
		switch *req.MealTiming {
		case "before_meal", "after_meal":
		default:
			return "meal_timing ต้องเป็น before_meal หรือ after_meal"
		}
	}
	return ""
}
