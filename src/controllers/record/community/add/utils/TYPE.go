package communityAddUtils

type AddRecordRequest struct {
	CID        string   `json:"cid"`        // optional — ถ้าไม่ส่ง = บันทึกของตัวเอง

	// ข้อมูลผู้ป่วย (required เมื่อ CID ส่งมาและยังไม่มีในระบบ)
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Gender    string `json:"gender"`
	BirthDate string `json:"birth_date"` // YYYY-MM-DD
	Age       int    `json:"age"`
	Phone     string `json:"phone"`

	BloodSugar *float64 `json:"blood_sugar"`
	MealTiming *string  `json:"meal_timing"`
	Systolic   *int     `json:"systolic"`
	Diastolic  *int     `json:"diastolic"`
	Pulse      *int     `json:"pulse"`
	Note       *string  `json:"note"`
	RecordedAt *string  `json:"recorded_at"`
}

type Response struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	ID      int64  `json:"id,omitempty"`
}
