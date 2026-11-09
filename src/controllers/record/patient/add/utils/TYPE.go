package patientAddUtils

type AddRecordRequest struct {
	BloodSugar  *float64 `json:"blood_sugar"`
	MealTiming  *string  `json:"meal_timing"`
	Systolic    *int     `json:"systolic"`
	Diastolic   *int     `json:"diastolic"`
	Pulse       *int     `json:"pulse"`
	Note        *string  `json:"note"`
	RecordedAt  *string  `json:"recorded_at"` // optional, YYYY-MM-DDTHH:MM:SS
}

type Response struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	ID      int64  `json:"id,omitempty"`
}
