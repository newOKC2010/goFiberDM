package dashboardHandler

import "time"

const (
	inLayout  = "02-01-2006"
	isoLayout = "2006-01-02"
	maxDays   = 366
)

// ParseRange — ช่วงวันที่ของกราฟ (DD-MM-YYYY) → ISO, บังคับส่งทั้งคู่
func ParseRange(dateFrom, dateTo string) (string, string, string) {
	if dateFrom == "" || dateTo == "" {
		return "", "", "กรุณาระบุช่วงวันที่"
	}
	from, err := time.Parse(inLayout, dateFrom)
	if err != nil {
		return "", "", "รูปแบบวันที่ต้องเป็น DD-MM-YYYY"
	}
	to, err := time.Parse(inLayout, dateTo)
	if err != nil {
		return "", "", "รูปแบบวันที่ต้องเป็น DD-MM-YYYY"
	}
	f, t := from.Format(isoLayout), to.Format(isoLayout)
	if f > t {
		return "", "", "date_from ต้องไม่มากกว่า date_to"
	}
	if to.Sub(from).Hours()/24 > maxDays {
		return "", "", "ช่วงวันที่ต้องไม่เกิน 366 วัน"
	}
	return f, t, ""
}
