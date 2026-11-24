package patientViewUtils

// RecordRow — 1 แถว dm_record ที่คืนให้ patient
type RecordRow struct {
	ID          int64    `json:"id"`
	RecordedAt  string   `json:"recorded_at"`  // ISO string
	BloodSugar  *float64 `json:"blood_sugar"`  // nullable
	MealTiming  *string  `json:"meal_timing"`  // nullable: 'before_meal' | 'after_meal'
	Systolic    *int     `json:"systolic"`     // nullable
	Diastolic   *int     `json:"diastolic"`    // nullable
	Pulse       *int     `json:"pulse"`        // nullable
	Note        *string  `json:"note"`         // nullable
	RecordedBy  string   `json:"recorded_by"`  // "ชื่อ นามสกุล" ผู้กรอก
}

// Filter — query params สำหรับคัดกรอง (ค่าว่าง = ไม่กรอง)
type Filter struct {
	Limit      int
	Offset     int
	DateFrom   string // DD-MM-YYYY → แปลงเป็น ISO แล้ว
	DateTo     string
	TimeFrom   string // HH:MM
	TimeTo     string
	MealTiming string // 'before_meal' | 'after_meal'
}

type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Total   int         `json:"total"`
	Data    []RecordRow `json:"data"`
}
