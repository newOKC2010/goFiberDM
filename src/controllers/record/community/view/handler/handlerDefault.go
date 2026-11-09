package communityViewHandler

import (
	"time"
	utils "dm_backend/src/controllers/record/community/view/utils"
)

func SetDefaultPagination(q *utils.GetRecordQuery) {
	if q.Page <= 0 { q.Page = 1 }
	if q.Limit <= 0 { q.Limit = 10 }
}

func ValidateQuery(q *utils.GetRecordQuery) string {
	if q.DateFrom != "" {
		if _, err := time.Parse("2006-01-02", q.DateFrom); err != nil {
			return "date_from รูปแบบไม่ถูกต้อง (YYYY-MM-DD)"
		}
	}
	if q.DateTo != "" {
		if _, err := time.Parse("2006-01-02", q.DateTo); err != nil {
			return "date_to รูปแบบไม่ถูกต้อง (YYYY-MM-DD)"
		}
	}
	if q.DateFrom != "" && q.DateTo != "" && q.DateFrom > q.DateTo {
		return "date_from ต้องไม่มากกว่า date_to"
	}
	if q.TimeFrom != "" {
		if _, err := time.Parse("15:04", q.TimeFrom); err != nil {
			return "time_from รูปแบบไม่ถูกต้อง (HH:MM)"
		}
	}
	if q.TimeTo != "" {
		if _, err := time.Parse("15:04", q.TimeTo); err != nil {
			return "time_to รูปแบบไม่ถูกต้อง (HH:MM)"
		}
	}
	if q.TimeFrom != "" && q.TimeTo != "" && q.TimeFrom > q.TimeTo {
		return "time_from ต้องไม่มากกว่า time_to"
	}
	return ""
}
