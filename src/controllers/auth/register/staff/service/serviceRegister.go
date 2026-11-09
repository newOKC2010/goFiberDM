package registerStaffService

import (
	"database/sql"
	"strings"

	conn "dm_backend/src/database/connection"
	utils "dm_backend/src/controllers/auth/register/staff/utils"
)

func EmailExists(email string) (bool, error) {
	var exists bool
	err := conn.DB.QueryRow(
		`SELECT EXISTS(SELECT 1 FROM dm_staff WHERE LOWER(email)=LOWER($1))`, email,
	).Scan(&exists)
	return exists, err
}

func CIDExists(cid string) (bool, error) {
	var exists bool
	err := conn.DB.QueryRow(
		`SELECT EXISTS(SELECT 1 FROM dm_staff WHERE cid=$1)`, cid,
	).Scan(&exists)
	return exists, err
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
