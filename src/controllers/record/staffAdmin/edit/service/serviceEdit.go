package staffEditService

import (
	"database/sql"
	"time"

	conn "dm_backend/src/database"
	addUtils "dm_backend/src/controllers/record/patient/add/utils"
)

// Update — แก้เฉพาะ record ที่ตัวเองบันทึกให้คนอื่น
// (recorded_by=me AND user_id!=me AND ยังไม่ถูกลบ)
// คืน patientID กับ recorded_at สำหรับส่ง alert
func Update(staffID, recordID int64, req addUtils.AddRequest) (bool, int64, time.Time, error) {
	var patientID int64
	var recAt time.Time
	err := conn.DB.QueryRow(`
		UPDATE dm_record SET
			blood_sugar = COALESCE($3, blood_sugar),
			meal_timing = COALESCE($4, meal_timing),
			systolic    = COALESCE($5, systolic),
			diastolic   = COALESCE($6, diastolic),
			pulse       = COALESCE($7, pulse),
			weight      = COALESCE($8, weight),
			waist       = COALESCE($9, waist),
			height      = COALESCE($10, height),
			note        = COALESCE($11, note)
		WHERE id=$1 AND recorded_by=$2 AND user_id<>$2 AND deleted_at IS NULL
		RETURNING user_id, recorded_at
	`, recordID, staffID,
		req.BloodSugar, req.MealTiming,
		req.Systolic, req.Diastolic, req.Pulse,
		req.Weight, req.Waist, req.Height, req.Note).Scan(&patientID, &recAt)
	if err == sql.ErrNoRows {
		return false, 0, recAt, nil
	}
	return err == nil, patientID, recAt, err
}
