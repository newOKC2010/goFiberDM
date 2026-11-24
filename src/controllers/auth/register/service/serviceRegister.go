package registerService

import (
	"database/sql"
	"strings"

	utils "dm_backend/src/controllers/auth/register/utils"
	conn "dm_backend/src/database"
)

// CIDRow ข้อมูล row ที่มี cid อยู่แล้ว
type CIDRow struct {
	ID    int64
	Email *string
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

// PhoneExists — เบอร์โทรซ้ำกับ user อื่นหรือไม่ (excludeID = row ตัวเองตอน update)
func PhoneExists(phone string, excludeID int64) (bool, error) {
	var exists bool
	err := conn.DB.QueryRow(
		`SELECT EXISTS(SELECT 1 FROM dm_user WHERE phone=$1 AND id != $2)`, phone, excludeID,
	).Scan(&exists)
	return exists, err
}

// FindByCID คืน row ที่มี cid หรือ nil ถ้าไม่มี
func FindByCID(cid string) (*CIDRow, error) {
	var row CIDRow
	err := conn.DB.QueryRow(
		`SELECT id, email FROM dm_user WHERE cid=$1`, cid,
	).Scan(&row.ID, &row.Email)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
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
