package patientViewHandler

import (
	utils "dm_backend/src/controllers/record/patient/view/utils"
	"time"
)

func SetDefaultPagination(q *utils.GetRecordQuery) {
	if q.Page <= 0 {
		q.Page = 1
	}
	if q.Limit <= 0 {
		q.Limit = 10
	}
}

func ValidateQuery(q *utils.GetRecordQuery) string {
	if q.DateFrom != "" {
		if _, err := time.Parse("2006-01-02", q.DateFrom); err != nil {
			return "วันที่เริ่มต้น รูปแบบไม่ถูกต้อง (YYYY-MM-DD)"
		}
	}
	if q.DateTo != "" {
		if _, err := time.Parse("2006-01-02", q.DateTo); err != nil {
			return "วันที่สิ้นสุด รูปแบบไม่ถูกต้อง (YYYY-MM-DD)"
		}
	}
	if q.DateFrom != "" && q.DateTo != "" && q.DateFrom > q.DateTo {
		return "วันที่เริ่มต้น ต้องไม่มากกว่า วันที่สิ้นสุด"
	}
	if q.TimeFrom != "" {
		if _, err := time.Parse("15:04", q.TimeFrom); err != nil {
			return "เวลาเริ่มต้น รูปแบบไม่ถูกต้อง (HH:MM)"
		}
	}
	if q.TimeTo != "" {
		if _, err := time.Parse("15:04", q.TimeTo); err != nil {
			return "เวลาสิ้นสุด รูปแบบไม่ถูกต้อง (HH:MM)"
		}
	}
	if q.TimeFrom != "" && q.TimeTo != "" && q.TimeFrom > q.TimeTo {
		return "เวลาเริ่มต้น ต้องไม่มากกว่า เวลาสิ้นสุด"
	}
	return ""
}
