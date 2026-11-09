package communityAddUtils

type AddRecordRequest struct {
	CID        string   `json:"cid"`        // optional — ถ้าไม่ส่ง = บันทึกของตัวเอง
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
