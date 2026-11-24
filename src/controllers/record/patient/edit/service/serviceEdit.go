package patientEditService

import (
	conn "dm_backend/src/database"
	addUtils "dm_backend/src/controllers/record/patient/add/utils"
)

// Update — แก้ record เฉพาะของตัวเองที่ยังไม่ถูกลบ
// COALESCE = ส่งมาเฉพาะ field ที่จะแก้ ที่เหลือคงค่าเดิม
// คืน false ถ้าไม่เจอ record (id ผิด / ไม่ใช่ของตัวเอง / ถูกลบแล้ว)
func Update(userID, recordID int64, req addUtils.AddRequest) (bool, error) {
	res, err := conn.DB.Exec(`
		UPDATE dm_record SET
			blood_sugar = COALESCE($3, blood_sugar),
			meal_timing = COALESCE($4, meal_timing),
			systolic    = COALESCE($5, systolic),
			diastolic   = COALESCE($6, diastolic),
			pulse       = COALESCE($7, pulse),
			note        = COALESCE($8, note)
		WHERE id=$1 AND user_id=$2 AND deleted_at IS NULL
	`, recordID, userID,
		req.BloodSugar, req.MealTiming,
		req.Systolic, req.Diastolic, req.Pulse, req.Note)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}
