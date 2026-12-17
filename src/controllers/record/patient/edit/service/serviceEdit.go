package patientEditService

import (
	"database/sql"
	"time"

	conn "dm_backend/src/database"
	addUtils "dm_backend/src/controllers/record/patient/add/utils"
)

// Update — แก้ record เฉพาะของตัวเองที่ยังไม่ถูกลบ
// COALESCE = ส่งมาเฉพาะ field ที่จะแก้ ที่เหลือคงค่าเดิม
// คืน found=false ถ้าไม่เจอ record (id ผิด / ไม่ใช่ของตัวเอง / ถูกลบแล้ว)
func Update(userID, recordID int64, req addUtils.AddRequest) (bool, time.Time, error) {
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
		WHERE id=$1 AND user_id=$2 AND deleted_at IS NULL
		RETURNING recorded_at
	`, recordID, userID,
		req.BloodSugar, req.MealTiming,
		req.Systolic, req.Diastolic, req.Pulse,
		req.Weight, req.Waist, req.Height, req.Note).Scan(&recAt)
	if err == sql.ErrNoRows {
		return false, recAt, nil
	}
	return err == nil, recAt, err
}
