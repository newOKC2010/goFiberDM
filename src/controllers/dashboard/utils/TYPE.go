package dashboardUtils

import recordUtils "dm_backend/src/controllers/record/patient/view/utils"

// Summary — การ์ดสรุป
type Summary struct {
	PatientActive        int `json:"patient_active"`
	PatientInactive      int `json:"patient_inactive"`
	StaffActive          int `json:"staff_active"`
	StaffPending         int `json:"staff_pending"`          // staff ที่ is_active=false
	RecordToday          int `json:"record_today"`
	RecordMonth          int `json:"record_month"`
	AbnormalPatientToday int `json:"abnormal_patient_today"` // จำนวนผู้ป่วยที่ค่าเกินเกณฑ์วันนี้
}

// TrendRow — สรุป 1 วันของผู้ป่วย 1 คน (ค่าเฉลี่ยเป็น null ถ้าวันนั้นไม่มีข้อมูล)
type TrendRow struct {
	Date           string   `json:"date"` // YYYY-MM-DD
	RecordCount    int      `json:"record_count"`
	AvgSugarBefore *float64 `json:"avg_sugar_before"`
	AvgSugarAfter  *float64 `json:"avg_sugar_after"`
	AvgSystolic    *float64 `json:"avg_systolic"`
	AvgDiastolic   *float64 `json:"avg_diastolic"`
	AvgWeight      *float64 `json:"avg_weight"`
	AvgWaist       *float64 `json:"avg_waist"`
	AvgHeight      *float64 `json:"avg_height"`
	AvgBMI         *float64 `json:"avg_bmi"`     // น้ำหนักเฉลี่ยวันนั้น / ส่วนสูงล่าสุดที่เคยบันทึก² — null ถ้ายังไม่เคยบันทึกส่วนสูง
	AbnormalCount  int      `json:"abnormal_count"`
}

// TrendPoint — 1 การวัดจริง (กราฟ DM/HT แสดงทุกเวลาในวัน ไม่เฉลี่ย)
type TrendPoint struct {
	At         string   `json:"at"`          // YYYY-MM-DD HH:MM
	BloodSugar *float64 `json:"blood_sugar"`
	MealTiming *string  `json:"meal_timing"`
	Systolic   *float64 `json:"systolic"`
	Diastolic  *float64 `json:"diastolic"`
}

// Patient — ตัวเลือกผู้ป่วยใน dropdown
type Patient struct {
	CID  string `json:"cid"`
	Name string `json:"name"`
}

// Threshold — เกณฑ์ค่าผิดปกติ (จาก env)
type Threshold struct {
	SugarLow  int `json:"sugar_low"`
	SugarHigh int `json:"sugar_high"`
	Systolic  int `json:"systolic"`
	Diastolic int `json:"diastolic"`
}

// Response — GET /dashboard (ภาพรวม)
type Response struct {
	Success   bool                    `json:"success"`
	Message   string                  `json:"message,omitempty"`
	Summary   *Summary                `json:"summary,omitempty"`
	Abnormal  []recordUtils.RecordRow `json:"abnormal"`
	Threshold *Threshold              `json:"threshold,omitempty"`
}

// TrendResponse — GET /dashboard/trend (รายบุคคล)
type TrendResponse struct {
	Success bool       `json:"success"`
	Message string     `json:"message,omitempty"`
	Patient *Patient     `json:"patient,omitempty"`
	Trend   []TrendRow   `json:"trend"`
	Points  []TrendPoint `json:"points"`
}

// PatientsResponse — GET /dashboard/patients
type PatientsResponse struct {
	Success  bool      `json:"success"`
	Message  string    `json:"message,omitempty"`
	Patients []Patient `json:"patients"`
}
