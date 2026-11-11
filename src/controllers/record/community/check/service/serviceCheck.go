package communityCheckService

import (
	"database/sql"
	utils "dm_backend/src/controllers/record/community/check/utils"
	conn "dm_backend/src/database"
)

// ตรวจเฉพาะ staff ที่ยังใช้งานอยู่ (staff ที่ถูกปิดใช้งาน = ย้ายเป็น patient แล้ว)
func CIDExistsInStaff(cid string) (bool, error) {
	var exists bool
	err := conn.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM dm_staff WHERE cid=$1 AND is_active=true)`, cid).Scan(&exists)
	return exists, err
}

type PatientResult struct {
	Info     *utils.PatientInfo
	HasEmail bool // true = มี email แล้ว (ลงทะเบียนแล้ว)
}

// GetPatientByCID คืน patient info + สถานะ email ถ้ามี CID ใน dm_patient
func GetPatientByCID(cid string) (*PatientResult, error) {
	var p utils.PatientInfo
	var birthDate sql.NullString
	var phone sql.NullString
	var gender sql.NullString
	var email sql.NullString

	err := conn.DB.QueryRow(
		`SELECT cid,
		        COALESCE(first_name,'') AS first_name,
		        COALESCE(last_name,'')  AS last_name,
		        gender, birth_date, COALESCE(age,0) AS age, phone, email
		 FROM dm_patient WHERE cid=$1`, cid,
	).Scan(&p.CID, &p.FirstName, &p.LastName, &gender, &birthDate, &p.Age, &phone, &email)

	if err == sql.ErrNoRows {
		return nil, nil // ไม่มีใน dm_patient
	}
	if err != nil {
		return nil, err
	}

	p.Gender    = gender.String
	p.BirthDate = birthDate.String
	p.Phone     = phone.String

	return &PatientResult{
		Info:     &p,
		HasEmail: email.Valid && email.String != "",
	}, nil
}
