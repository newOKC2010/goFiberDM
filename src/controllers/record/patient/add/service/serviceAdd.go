package patientAddService

import (
	"time"

	conn "dm_backend/src/database"
	utils "dm_backend/src/controllers/record/patient/add/utils"
)

// Insert — บันทึก record ของ patient (user_id=recorded_by เพราะกรอกเอง)
// คืน recorded_at จริงจาก DB
func Insert(userID int64, req utils.AddRequest) (time.Time, error) {
	var recAt time.Time
	err := conn.DB.QueryRow(`
		INSERT INTO dm_record
			(user_id, recorded_by, blood_sugar, meal_timing, systolic, diastolic, pulse, weight, waist, height, note)
		VALUES ($1, $1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING recorded_at
	`, userID,
		req.BloodSugar, req.MealTiming,
		req.Systolic, req.Diastolic, req.Pulse,
		req.Weight, req.Waist, req.Height, req.Note).Scan(&recAt)
	return recAt, err
}
