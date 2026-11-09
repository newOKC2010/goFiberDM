package registerPatientService

import (
	"database/sql"
	"strings"

	conn "dm_backend/src/database/connection"
	utils "dm_backend/src/controllers/auth/register/patient/utils"
)

func EmailExists(email string) (bool, error) {
	var exists bool
	err := conn.DB.QueryRow(
		`SELECT EXISTS(SELECT 1 FROM dm_patient WHERE LOWER(email)=LOWER($1))`, email,
	).Scan(&exists)
	return exists, err
}

func CIDExists(cid string) (bool, error) {
	var exists bool
	err := conn.DB.QueryRow(
		`SELECT EXISTS(SELECT 1 FROM dm_patient WHERE cid=$1)`, cid,
	).Scan(&exists)
	return exists, err
}

func CreatePatient(req utils.RegisterRequest) error {
	var cid, birthDate, phone sql.NullString
	var age sql.NullInt32

	if req.CID != "" {
		cid = sql.NullString{String: req.CID, Valid: true}
	}
	if req.BirthDate != "" {
		birthDate = sql.NullString{String: req.BirthDate, Valid: true}
	}
	if req.Phone != "" {
		phone = sql.NullString{String: req.Phone, Valid: true}
	}
	if req.Age != nil {
		age = sql.NullInt32{Int32: int32(*req.Age), Valid: true}
	}

	_, err := conn.DB.Exec(
		`INSERT INTO dm_patient (cid, first_name, last_name, gender, birth_date, age, phone, email)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		cid,
		strings.TrimSpace(req.FirstName),
		strings.TrimSpace(req.LastName),
		req.Gender,
		birthDate,
		age,
		phone,
		strings.ToLower(strings.TrimSpace(req.Email)),
	)
	return err
}
