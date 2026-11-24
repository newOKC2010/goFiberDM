package registerService

import (
	"database/sql"
	"strings"
	"time"

	authShared "dm_backend/src/controllers/auth/shared"
	utils "dm_backend/src/controllers/auth/register/utils"
	conn "dm_backend/src/database"
	loadEnv "dm_backend/src/loadenv"
)

// CIDRow ข้อมูล row ที่มี cid อยู่แล้ว
type CIDRow struct {
	ID           int64
	Email        *string
	BirthDate    *time.Time
	OtpCode      *string
	OtpExpiresAt *time.Time
}

// AdminRecipient ผู้รับแจ้งเตือน (role=admin)
type AdminRecipient struct {
	Email string
	CID   string
}

func EmailExists(email string) (bool, error) {
	var exists bool
	err := conn.DB.QueryRow(
		`SELECT EXISTS(SELECT 1 FROM dm_user WHERE LOWER(email)=LOWER($1))`, email,
	).Scan(&exists)
	return exists, err
}

// FindByCID คืน row ที่มี cid หรือ nil ถ้าไม่มี
func FindByCID(cid string) (*CIDRow, error) {
	var row CIDRow
	err := conn.DB.QueryRow(
		`SELECT id, email, birth_date, otp_code, otp_expires_at FROM dm_user WHERE cid=$1`, cid,
	).Scan(&row.ID, &row.Email, &row.BirthDate, &row.OtpCode, &row.OtpExpiresAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// SaveOTPByID บันทึก OTP ลง row (ใช้ตอน claim บัญชี — row ยังไม่มี email)
func SaveOTPByID(id int64, otpCode string) error {
	sec := authShared.GetExpiresInSeconds(loadEnv.LoadOTPExpiresIn(), 300)
	expiresAt := time.Now().Add(time.Duration(sec) * time.Second)
	_, err := conn.DB.Exec(
		`UPDATE dm_user SET otp_code=$1, otp_expires_at=$2, updated_at=NOW() WHERE id=$3`,
		otpCode, expiresAt, id,
	)
	return err
}

func nullEmail(email string) sql.NullString {
	if email == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: email, Valid: true}
}

func CreateUser(req utils.RegisterRequest, isActive bool) error {
	_, err := conn.DB.Exec(
		`INSERT INTO dm_user (cid, first_name, last_name, gender, birth_date, phone, email, role, is_active)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		req.CID,
		strings.TrimSpace(req.FirstName),
		strings.TrimSpace(req.LastName),
		req.Gender,
		req.BirthDate,
		strings.TrimSpace(req.Phone),
		nullEmail(strings.ToLower(strings.TrimSpace(req.Email))),
		req.Role,
		isActive,
	)
	return err
}

// UpdateUser — กรณี cid มีอยู่แล้วแต่ยังไม่มี email (staff เคยลงให้) → update row เดิม
func UpdateUser(id int64, req utils.RegisterRequest, isActive bool) error {
	_, err := conn.DB.Exec(
		`UPDATE dm_user
		 SET first_name=$1, last_name=$2, gender=$3, birth_date=$4, phone=$5,
		     email=$6, role=$7, is_active=$8,
		     otp_code=NULL, otp_expires_at=NULL, updated_at=NOW()
		 WHERE id=$9`,
		strings.TrimSpace(req.FirstName),
		strings.TrimSpace(req.LastName),
		req.Gender,
		req.BirthDate,
		strings.TrimSpace(req.Phone),
		nullEmail(strings.ToLower(strings.TrimSpace(req.Email))),
		req.Role,
		isActive,
		id,
	)
	return err
}

// GetAdmins — admin ทั้งหมดที่ active (สำหรับแจ้งเตือน email + LINE)
func GetAdmins() ([]AdminRecipient, error) {
	rows, err := conn.DB.Query(
		`SELECT email, cid FROM dm_user WHERE role='admin' AND is_active=true`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []AdminRecipient
	for rows.Next() {
		var a AdminRecipient
		if err := rows.Scan(&a.Email, &a.CID); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, nil
}
