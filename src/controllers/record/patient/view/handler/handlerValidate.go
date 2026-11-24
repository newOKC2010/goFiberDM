package patientViewHandler

import (
	"time"

	regHandler "dm_backend/src/controllers/auth/register/handler"
	utils "dm_backend/src/controllers/record/patient/view/utils"
)

// ParseFilters แปลง+validate query params → Filter (msg != "" คือ error)
// date: DD-MM-YYYY, time: HH:MM
func ParseFilters(dateFrom, dateTo, timeFrom, timeTo, mealTiming string) (utils.Filter, string) {
	var f utils.Filter
	for _, d := range []struct {
		src string
		dst *string
	}{
		{dateFrom, &f.DateFrom},
		{dateTo, &f.DateTo},
	} {
		if d.src == "" {
			continue
		}
		if _, err := time.Parse("02-01-2006", d.src); err != nil {
			return f, "รูปแบบวันที่ต้องเป็น DD-MM-YYYY"
		}
		*d.dst = regHandler.ToISODate(d.src)
	}
	for _, t := range []struct {
		src string
		dst *string
	}{
		{timeFrom, &f.TimeFrom},
		{timeTo, &f.TimeTo},
	} {
		if t.src == "" {
			continue
		}
		if _, err := time.Parse("15:04", t.src); err != nil {
			return f, "รูปแบบเวลาต้องเป็น HH:MM"
		}
		*t.dst = t.src
	}
	if f.DateFrom != "" && f.DateTo != "" && f.DateFrom > f.DateTo {
		return f, "date_from ต้องไม่มากกว่า date_to"
	}
	if f.TimeFrom != "" && f.TimeTo != "" && f.TimeFrom > f.TimeTo {
		return f, "time_from ต้องไม่มากกว่า time_to"
	}
	if mealTiming != "" && mealTiming != "before_meal" && mealTiming != "after_meal" {
		return f, "meal_timing ต้องเป็น before_meal หรือ after_meal"
	}
	f.MealTiming = mealTiming
	return f, ""
}
