package registerPatientService

import (
	"strings"

	utils "dm_backend/src/controllers/auth/register/patient/utils"
	conn "dm_backend/src/database"
)

// EmailExists ตรวจ email ซ้ำทั้ง 2 ตาราง
// ยกเว้น staff row ที่ CID เดียวกันและถูกปิดใช้งานแล้ว (กรณี staff ย้ายมาเป็น patient)
func EmailExists(email, cid string) (bool, error) {
	var inPatient, inStaff bool
	if err := conn.DB.QueryRow(
		`SELECT EXISTS(SELECT 1 FROM dm_patient WHERE LOWER(email)=LOWER($1))`, email,
	).Scan(&inPatient); err != nil {
		return false, err
	}
	if err := conn.DB.QueryRow(
		`SELECT EXISTS(SELECT 1 FROM dm_staff
		 WHERE LOWER(email)=LOWER($1) AND NOT (cid=$2 AND is_active=false))`, email, cid,
	).Scan(&inStaff); err != nil {
		return false, err
	}
	return inPatient || inStaff, nil
}

// CIDExistsResult ผลตรวจ CID
type CIDExistsResult struct {
	InStaff         bool // อยู่ใน dm_staff ที่ยังใช้งานอยู่ (is_active=true)
	InPatientFull   bool // อยู่ใน dm_patient และมี email แล้ว (ลงทะเบียนแล้ว)
	InPatientNoCID  bool // อยู่ใน dm_patient แต่ email = NULL (staff เคยลงให้)
}

func CheckCID(cid string) (CIDExistsResult, error) {
	var res CIDExistsResult
	// staff ที่ถูกปิดใช้งานแล้ว (is_active=false) สมัครเป็น patient ได้ (ย้ายสถานะ)
	if err := conn.DB.QueryRow(
		`SELECT EXISTS(SELECT 1 FROM dm_staff WHERE cid=$1 AND is_active=true)`, cid,
	).Scan(&res.InStaff); err != nil {
		return res, err
	}
	if err := conn.DB.QueryRow(
		`SELECT EXISTS(SELECT 1 FROM dm_patient WHERE cid=$1 AND email IS NOT NULL AND email != '')`, cid,
	).Scan(&res.InPatientFull); err != nil {
		return res, err
	}
	if err := conn.DB.QueryRow(
		`SELECT EXISTS(SELECT 1 FROM dm_patient WHERE cid=$1 AND (email IS NULL OR email = ''))`, cid,
	).Scan(&res.InPatientNoCID); err != nil {
		return res, err
	}
	return res, nil
}

func CreatePatient(req utils.RegisterRequest) error {
	_, err := conn.DB.Exec(
		`INSERT INTO dm_patient (cid, first_name, last_name, gender, birth_date, age, phone, email)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		req.CID,
		strings.TrimSpace(req.FirstName),
		strings.TrimSpace(req.LastName),
		req.Gender,
		req.BirthDate,
		req.Age,
		strings.TrimSpace(req.Phone),
		strings.ToLower(strings.TrimSpace(req.Email)),
	)
	return err
}

// UpdatePatient — กรณี CID มีอยู่แล้วใน dm_patient แต่ยังไม่มี email (staff เคยลงให้)
func UpdatePatient(req utils.RegisterRequest) error {
	_, err := conn.DB.Exec(
		`UPDATE dm_patient
		 SET first_name=$1, last_name=$2, gender=$3, birth_date=$4, age=$5, phone=$6, email=$7
		 WHERE cid=$8`,
		strings.TrimSpace(req.FirstName),
		strings.TrimSpace(req.LastName),
		req.Gender,
		req.BirthDate,
		req.Age,
		strings.TrimSpace(req.Phone),
		strings.ToLower(strings.TrimSpace(req.Email)),
		req.CID,
	)
	return err
}
