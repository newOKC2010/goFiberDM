package communityAddHandler

import (
	"strings"
	utils "dm_backend/src/controllers/record/community/add/utils"
)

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
