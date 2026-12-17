package staffAddService

import (
	"database/sql"
	"time"

	conn "dm_backend/src/database"
	utils "dm_backend/src/controllers/record/staffAdmin/add/utils"
)

// PatientTarget — ผู้ป่วยที่ staff จะบันทึกให้
type PatientTarget struct {
	ID       int64
	Role     string
	IsActive bool
}

// FindPatientByCID — nil = ไม่พบ cid นี้
func FindPatientByCID(cid string) (*PatientTarget, error) {
	var p PatientTarget
	err := conn.DB.QueryRow(
		`SELECT id, COALESCE(role,''), is_active FROM dm_user WHERE cid=$1`, cid,
	).Scan(&p.ID, &p.Role, &p.IsActive)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// Insert — บันทึกให้ผู้ป่วย (recorded_by = staff ที่กรอก)
func Insert(patientID, recorderID int64, req utils.AddRequest) (time.Time, error) {
	var recAt time.Time
	err := conn.DB.QueryRow(`
		INSERT INTO dm_record
			(user_id, recorded_by, blood_sugar, meal_timing, systolic, diastolic, pulse, weight, waist, height, note)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING recorded_at
	`, patientID, recorderID,
		req.BloodSugar, req.MealTiming,
		req.Systolic, req.Diastolic, req.Pulse,
		req.Weight, req.Waist, req.Height, req.Note).Scan(&recAt)
	return recAt, err
}
