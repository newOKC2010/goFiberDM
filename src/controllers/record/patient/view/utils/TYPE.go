package patientViewUtils

// RecordRow — 1 แถว dm_record
type RecordRow struct {
	ID          int64    `json:"id"`
	RecordedAt  string   `json:"recorded_at"`            // ISO string
	BloodSugar  *float64 `json:"blood_sugar"`            // nullable
	MealTiming  *string  `json:"meal_timing"`            // nullable: 'before_meal' | 'after_meal'
	Systolic    *int     `json:"systolic"`               // nullable
	Diastolic   *int     `json:"diastolic"`              // nullable
	Pulse       *int     `json:"pulse"`                  // nullable
	Weight      *float64 `json:"weight"`                 // nullable: น้ำหนัก (kg)
	Waist       *float64 `json:"waist"`                  // nullable: รอบเอว (cm)
	Height      *float64 `json:"height"`                 // nullable: ส่วนสูง (cm)
	Note        *string  `json:"note"`                   // nullable
	RecordedBy  string   `json:"recorded_by"`            // "ชื่อ นามสกุล" ผู้กรอก
	PatientName string   `json:"patient_name,omitempty"` // เฉพาะ staff view
	PatientCID  string   `json:"patient_cid,omitempty"`  // เฉพาะ staff view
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
	CID        string // เฉพาะ staff view
	Name       string // เฉพาะ staff view: ค้นชื่อ/นามสกุล
}

type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Total   int         `json:"total"`
	Data    []RecordRow `json:"data"`
}
