package loginService

import (
	"database/sql"
	"time"

	authShared "dm_backend/src/controllers/auth/shared"
	conn "dm_backend/src/database"
	loadEnv "dm_backend/src/loadenv"
)

type AccountInfo struct {
	ID           int64
	Email        string
	CID          *string
	FirstName    string
	LastName     string
	Role         string // 'patient' | 'community' | 'hospital'
	IsActive     bool
	OtpCode      *string
	OtpExpiresAt *time.Time
	TableName    string // 'patient' | 'staff'
}

func FindByEmail(email string) (*AccountInfo, error) {
	// ค้นหาใน dm_patient ก่อน
	var a AccountInfo
	err := conn.DB.QueryRow(
		`SELECT id, cid, email, first_name, last_name, 'patient' AS role, is_active, otp_code, otp_expires_at
		 FROM dm_patient WHERE LOWER(email)=LOWER($1)`, email,
	).Scan(&a.ID, &a.CID, &a.Email, &a.FirstName, &a.LastName, &a.Role, &a.IsActive, &a.OtpCode, &a.OtpExpiresAt)
	if err == nil {
		a.TableName = "patient"
		return &a, nil
	}

	// ถ้าไม่เจอ ค้นหาใน dm_staff
	err = conn.DB.QueryRow(
		`SELECT id, cid, email, first_name, last_name, role, is_active, otp_code, otp_expires_at
		 FROM dm_staff WHERE LOWER(email)=LOWER($1)`, email,
	).Scan(&a.ID, &a.CID, &a.Email, &a.FirstName, &a.LastName, &a.Role, &a.IsActive, &a.OtpCode, &a.OtpExpiresAt)
	if err == nil {
		a.TableName = "staff"
		return &a, nil
	}

	return nil, sql.ErrNoRows
}

func SaveOTP(table, email, otpCode string) error {
	sec := authShared.GetExpiresInSeconds(loadEnv.LoadOTPExpiresIn(), 300)
	expiresAt := time.Now().Add(time.Duration(sec) * time.Second)
	tbl := "dm_patient"
	if table == "staff" {
		tbl = "dm_staff"
	}
	_, err := conn.DB.Exec(
		`UPDATE `+tbl+` SET otp_code=$1, otp_expires_at=$2, updated_at=NOW()
		 WHERE LOWER(email)=LOWER($3) AND is_active=true`,
		otpCode, expiresAt, email,
	)
	return err
}

func SaveToken(table string, id int64, token string) error {
	sec := authShared.GetExpiresInSeconds(loadEnv.LoadJWT().ExpireIn, 3600)
	expiresAt := time.Now().Add(time.Duration(sec) * time.Second)

	if table == "staff" {
		_, err := conn.DB.Exec(
			`INSERT INTO dm_staff_token (staff_id, token, expires_at)
			 VALUES ($1,$2,$3)
			 ON CONFLICT (staff_id) DO UPDATE SET token=$2, expires_at=$3, login_last=NOW()`,
			id, token, expiresAt,
		)
		return err
	}
	_, err := conn.DB.Exec(
		`INSERT INTO dm_patient_token (patient_id, token, expires_at)
		 VALUES ($1,$2,$3)
		 ON CONFLICT (patient_id) DO UPDATE SET token=$2, expires_at=$3, login_last=NOW()`,
		id, token, expiresAt,
	)
	return err
}
