package registerStaffService

import (
	"database/sql"
	"strings"

	utils "dm_backend/src/controllers/auth/register/staff/utils"
	conn "dm_backend/src/database"
)

// EmailExists ตรวจ email ซ้ำทั้ง 2 ตาราง ยกเว้น:
// - patient row ที่ CID เดียวกัน (patient ย้ายมาเป็น staff — จะปิด account เดิมตอน admin อนุมัติ)
// - staff row ที่ CID เดียวกันและ inactive (staff เดิมสมัครกลับมา)
func EmailExists(email, cid string) (bool, error) {
	var inStaff, inPatient bool
	if err := conn.DB.QueryRow(
		`SELECT EXISTS(SELECT 1 FROM dm_staff
		 WHERE LOWER(email)=LOWER($1) AND NOT ($2 != '' AND cid=$2 AND is_active=false))`, email, cid,
	).Scan(&inStaff); err != nil {
		return false, err
	}
	if err := conn.DB.QueryRow(
		`SELECT EXISTS(SELECT 1 FROM dm_patient
		 WHERE LOWER(email)=LOWER($1) AND ($2 = '' OR cid != $2))`, email, cid,
	).Scan(&inPatient); err != nil {
		return false, err
	}
	return inStaff || inPatient, nil
}

// StaffCIDStatus สถานะ CID ใน dm_staff
type StaffCIDStatus struct {
	Exists   bool
	IsActive bool
	StaffID  int64
}

// CheckStaffCID ตรวจ CID ใน dm_staff — CID ที่อยู่ใน dm_patient สมัคร staff ได้ (ย้ายสถานะ)
func CheckStaffCID(cid string) (StaffCIDStatus, error) {
	var s StaffCIDStatus
	err := conn.DB.QueryRow(
		`SELECT id, is_active FROM dm_staff WHERE cid=$1`, cid,
	).Scan(&s.StaffID, &s.IsActive)
	if err == sql.ErrNoRows {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	s.Exists = true
	return s, nil
}

// ReRegisterStaff — staff เดิมที่ถูกปิดใช้งาน สมัครกลับมาใหม่ (อัพเดท row เดิม รอ admin อนุมัติ)
func ReRegisterStaff(staffID int64, req utils.RegisterRequest, role string) error {
	_, err := conn.DB.Exec(
		`UPDATE dm_staff
		 SET first_name=$1, last_name=$2, role=$3, facility_code=$4, facility_name=$5,
		     email=$6, is_active=false, updated_at=NOW()
		 WHERE id=$7`,
		strings.TrimSpace(req.FirstName),
		strings.TrimSpace(req.LastName),
		role,
		req.FacilityCode,
		strings.TrimSpace(req.FacilityName),
		strings.ToLower(strings.TrimSpace(req.Email)),
		staffID,
	)
	return err
}

func CreateStaff(req utils.RegisterRequest, role string) error {
	var cid sql.NullString
	if req.CID != "" {
		cid = sql.NullString{String: req.CID, Valid: true}
	}

	_, err := conn.DB.Exec(
		`INSERT INTO dm_staff (cid, first_name, last_name, role, facility_code, facility_name, email, is_active)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,false)`,
		cid,
		strings.TrimSpace(req.FirstName),
		strings.TrimSpace(req.LastName),
		role,
		req.FacilityCode,
		strings.TrimSpace(req.FacilityName),
		strings.ToLower(strings.TrimSpace(req.Email)),
	)
	return err
}
