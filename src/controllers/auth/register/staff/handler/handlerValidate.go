package registerStaffHandler

import "regexp"

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

const HospitalFacilityCode = "11301"

func ValidateEmail(email string) string {
	if email == "" {
		return "กรุณาระบุ email"
	}
	if !emailRegex.MatchString(email) {
		return "รูปแบบ email ไม่ถูกต้อง"
	}
	return ""
}

func ValidateCID(cid string) string {
	if cid != "" && len(cid) != 13 {
		return "เลขบัตรประชาชนต้องมี 13 หลัก"
	}
	return ""
}

// ResolveRole คืนค่า role จาก facility_code
func ResolveRole(facilityCode string) string {
	if facilityCode == HospitalFacilityCode {
		return "hospital"
	}
	return "community"
}
