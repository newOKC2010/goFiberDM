package dashboardHandler

import "time"

const (
	inLayout  = "02-01-2006"
	isoLayout = "2006-01-02"
	maxDays   = 366
)

// ParseRange — ช่วงวันที่ของกราฟ (DD-MM-YYYY) → ISO
// ไม่ส่ง date_to = วันนี้, ไม่ส่ง date_from = ย้อนหลัง 7 วันจาก date_to
func ParseRange(dateFrom, dateTo string) (string, string, string) {
	to := time.Now()
	if dateTo != "" {
		t, err := time.Parse(inLayout, dateTo)
		if err != nil {
			return "", "", "รูปแบบวันที่ต้องเป็น DD-MM-YYYY"
		}
		to = t
	}
	from := to.AddDate(0, 0, -6)
	if dateFrom != "" {
		t, err := time.Parse(inLayout, dateFrom)
		if err != nil {
			return "", "", "รูปแบบวันที่ต้องเป็น DD-MM-YYYY"
		}
		from = t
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
