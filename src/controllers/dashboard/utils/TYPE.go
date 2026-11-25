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

// TrendRow — สรุป 1 วัน (ค่าเฉลี่ยเป็น null ถ้าวันนั้นไม่มีข้อมูล)
type TrendRow struct {
	Date           string   `json:"date"` // YYYY-MM-DD
	RecordCount    int      `json:"record_count"`
	AvgSugarBefore *float64 `json:"avg_sugar_before"`
	AvgSugarAfter  *float64 `json:"avg_sugar_after"`
	AvgSystolic    *float64 `json:"avg_systolic"`
	AvgDiastolic   *float64 `json:"avg_diastolic"`
	AbnormalCount  int      `json:"abnormal_count"`
}

type Response struct {
	Success  bool                    `json:"success"`
	Message  string                  `json:"message,omitempty"`
	Summary  *Summary                `json:"summary,omitempty"`
	Abnormal []recordUtils.RecordRow `json:"abnormal"`
	Trend    []TrendRow              `json:"trend"`
}
