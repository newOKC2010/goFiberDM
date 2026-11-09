package communityEditHandler

import utils "dm_backend/src/controllers/record/community/edit/utils"

func ValidateEditRecord(req *utils.EditRecordRequest) string {
	if req.BloodSugar == nil && req.Systolic == nil && req.Diastolic == nil &&
		req.MealTiming == nil && req.Pulse == nil && req.Note == nil && req.RecordedAt == nil {
		return "กรุณาระบุข้อมูลที่ต้องการแก้ไขอย่างน้อยหนึ่งรายการ"
	}
	if req.BloodSugar != nil && *req.BloodSugar <= 0 {
		return "blood_sugar ต้องมากกว่า 0"
	}
	if req.Systolic != nil && *req.Systolic <= 0 {
		return "systolic ต้องมากกว่า 0"
	}
	if req.Diastolic != nil && *req.Diastolic <= 0 {
		return "diastolic ต้องมากกว่า 0"
	}
	if req.Pulse != nil && *req.Pulse <= 0 {
		return "pulse ต้องมากกว่า 0"
	}
	if req.MealTiming != nil {
		switch *req.MealTiming {
		case "before_meal", "after_meal":
		default:
			return "meal_timing ต้องเป็น before_meal หรือ after_meal"
		}
	}
	return ""
}
