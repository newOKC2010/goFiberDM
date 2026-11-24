package patientAddUtils

// AddRequest — patient บันทึกข้อมูลสุขภาพตัวเอง
// ทุก field optional แต่ต้องมีค่าใดค่าหนึ่ง (น้ำตาลหรือความดัน)
type AddRequest struct {
	BloodSugar *int    `json:"blood_sugar"` // ต้องมี meal_timing คู่กัน
	MealTiming *string `json:"meal_timing"` // 'before_meal' | 'after_meal'
	Systolic   *int    `json:"systolic"`    // ต้องมี diastolic คู่กัน
	Diastolic  *int    `json:"diastolic"`
	Pulse      *int    `json:"pulse"`
	Note       *string `json:"note"`
}

type Response struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}
