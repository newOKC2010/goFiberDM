package registerPatientService

import (
	"strings"

	utils "dm_backend/src/controllers/auth/register/patient/utils"
	conn "dm_backend/src/database"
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
