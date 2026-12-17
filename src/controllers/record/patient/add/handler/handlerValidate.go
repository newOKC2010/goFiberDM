package patientAddHandler

import utils "dm_backend/src/controllers/record/patient/add/utils"

// Validate — ตรวจ request ก่อน insert
func Validate(req utils.AddRequest) string {
	if req.BloodSugar == nil && req.Systolic == nil && req.Pulse == nil &&
		req.Weight == nil && req.Waist == nil && req.Height == nil {
		return "กรุณาระบุค่าสุขภาพอย่างน้อยหนึ่งค่า"
	}
	if req.BloodSugar != nil && req.MealTiming == nil {
		return "กรุณาระบุช่วงมื้ออาหาร (meal_timing)"
	}
	if req.MealTiming != nil && *req.MealTiming != "before_meal" && *req.MealTiming != "after_meal" {
		return "meal_timing ต้องเป็น before_meal หรือ after_meal"
	}
	if (req.Systolic == nil) != (req.Diastolic == nil) {
		return "กรุณาระบุ systolic และ diastolic คู่กัน"
	}
	checks := []struct {
		val *int
		msg string
	}{
		{req.BloodSugar, "ค่าน้ำตาล"},
		{req.Systolic, "ค่าความดันตัวบน"},
		{req.Diastolic, "ค่าความดันตัวล่าง"},
		{req.Pulse, "ค่าชีพจร"},
	}
	for _, c := range checks {
		if c.val != nil && (*c.val <= 0 || *c.val > 999) {
			return c.msg + "ต้องเป็นตัวเลข 1-999"
		}
	}
	if req.Weight != nil && (*req.Weight <= 0 || *req.Weight > 500) {
		return "น้ำหนักต้องเป็นตัวเลข 1-500"
	}
	if req.Waist != nil && (*req.Waist <= 0 || *req.Waist > 300) {
		return "รอบเอวต้องเป็นตัวเลข 1-300"
	}
	if req.Height != nil && (*req.Height <= 0 || *req.Height > 300) {
		return "ส่วนสูงต้องเป็นตัวเลข 1-300"
	}
	return ""
}
