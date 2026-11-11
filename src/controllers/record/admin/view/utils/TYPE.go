package adminViewUtils

type RecordItem struct {
	ID           int64    `json:"id"`
	PatientCID   string   `json:"patient_cid"`
	PatientName  string   `json:"patient_name"`
	StaffName    *string  `json:"staff_name"`
	RecordedAt   string   `json:"recorded_at"`
	BloodSugar   *float64 `json:"blood_sugar"`
	MealTiming   *string  `json:"meal_timing"`
	Systolic     *int     `json:"systolic"`
	Diastolic    *int     `json:"diastolic"`
	Pulse        *int     `json:"pulse"`
	RecorderType string   `json:"recorder_type"`
	Note         *string  `json:"note"`
}

type GetRecordQuery struct {
	Page     int    `query:"page"`
	Limit    int    `query:"limit"`
	Search   string `query:"search"`    // ชื่อผู้ป่วย หรือ CID
	DateFrom string `query:"date_from"`
	DateTo   string `query:"date_to"`
	TimeFrom string `query:"time_from"`
	TimeTo   string `query:"time_to"`
}

type GetRecordResponse struct {
	Success bool         `json:"success"`
	Message string       `json:"message"`
	Data    []RecordItem `json:"data"`
	Total   int          `json:"total"`
}
