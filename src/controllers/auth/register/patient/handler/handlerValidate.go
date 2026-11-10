package registerPatientHandler

import (
	"regexp"
	"time"
)

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
var validGenders = map[string]bool{"ชาย": true, "หญิง": true}

func ValidateEmail(email string) string {
	if email == "" {
		return "กรุณาระบุ email"
	}
	if !emailRegex.MatchString(email) {
		return "รูปแบบ email ไม่ถูกต้อง"
	}
	return ""
}

func ValidateGender(gender string) string {
	if !validGenders[gender] {
		return "เพศต้องเป็น ชาย / หญิง / อื่นๆ"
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
	if _, err := time.Parse("2006-01-02", birthDate); err != nil {
		return "รูปแบบวันเกิดไม่ถูกต้อง (YYYY-MM-DD)"
	}
	return ""
}

func ValidateAge(age int) string {
	if age <= 0 || age > 150 {
		return "กรุณาระบุอายุให้ถูกต้อง"
	}
	return ""
}

func ValidatePhone(phone string) string {
	if phone == "" {
		return "กรุณาระบุเบอร์โทร"
	}
	return ""
}
