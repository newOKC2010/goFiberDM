package communityViewUtils

type RecordItem struct {
	ID           int64    `json:"id"`
	PatientID    string   `json:"patient_cid"`
	PatientName  string   `json:"patient_name"`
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
	DateFrom string `query:"date_from"` // YYYY-MM-DD
	DateTo   string `query:"date_to"`   // YYYY-MM-DD
	TimeFrom string `query:"time_from"` // HH:MM
	TimeTo   string `query:"time_to"`   // HH:MM
}

type GetRecordResponse struct {
	Success bool         `json:"success"`
	Message string       `json:"message"`
	Data    []RecordItem `json:"data"`
	Total   int          `json:"total"`
}
