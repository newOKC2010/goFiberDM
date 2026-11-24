package registerHandler

import (
	"regexp"
	"time"
)

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
var phoneRegex = regexp.MustCompile(`^[0-9]{10}$`)
var validGenders = map[string]bool{"ชาย": true, "หญิง": true}

func ValidateEmail(email string) string {
	if email == "" {
		return "" // optional
	}
	if !emailRegex.MatchString(email) {
		return "รูปแบบ email ไม่ถูกต้อง"
	}
	return ""
}

func ValidateGender(gender string) string {
	if !validGenders[gender] {
		return "เพศต้องเป็น ชาย หรือ หญิง"
	}
	return ""
}

func ValidateCID(cid string) string {
	if cid == "" {
		return "กรุณาระบุเลขบัตรประชาชน"
	}
	if len(cid) != 13 {
		return "เลขบัตรประชาชนต้องมี 13 หลัก"
	}
	return ""
}

func ValidateBirthDate(birthDate string) string {
	if birthDate == "" {
		return "กรุณาระบุวันเกิด"
	}
	if _, err := time.Parse("02-01-2006", birthDate); err != nil {
		return "รูปแบบวันเกิดไม่ถูกต้อง (DD-MM-YYYY)"
	}
	return ""
}

// ToISODate แปลง DD-MM-YYYY → YYYY-MM-DD สำหรับเก็บลง DB
func ToISODate(birthDate string) string {
	t, err := time.Parse("02-01-2006", birthDate)
	if err != nil {
		return birthDate
	}
	return t.Format("2006-01-02")
}

func ValidatePhone(phone string) string {
	if phone == "" {
		return "กรุณาระบุเบอร์โทร"
	}
	if !phoneRegex.MatchString(phone) {
		return "เบอร์โทรต้องเป็นตัวเลข 10 หลัก"
	}
	return ""
}

func ValidateRole(role string) string {
	if role != "patient" && role != "staff" {
		return "ประเภทผู้ใช้ต้องเป็น ผู้ป่วย หรือ เจ้าหน้าที่"
	}
	return ""
}
