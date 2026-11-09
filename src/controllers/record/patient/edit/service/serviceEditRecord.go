package patientEditService

import (
	"fmt"

	conn "dm_backend/src/database"
	utils "dm_backend/src/controllers/record/patient/edit/utils"
)

// คืน false ถ้าไม่พบ record หรือ record ไม่ใช่ของ patient นี้
func EditRecord(recordID, patientID int64, req utils.EditRecordRequest) (bool, error) {
	// ตรวจสิทธิ์: record ต้องเป็นของ patient คนนี้เท่านั้น
	var owner int64
	err := conn.DB.QueryRow(
		`SELECT patient_id FROM dm_record WHERE id=$1 AND deleted_at IS NULL`, recordID,
	).Scan(&owner)
	if err != nil {
		return false, nil // ไม่พบ record
	}
	if owner != patientID {
		return false, fmt.Errorf("forbidden")
	}

	// สร้าง SET clause แบบ dynamic
	setClauses := []string{}
	args := []interface{}{}
	i := 1

	if req.BloodSugar != nil {
		setClauses = append(setClauses, fmt.Sprintf("blood_sugar=$%d", i))
		args = append(args, *req.BloodSugar)
		i++
	}
	if req.MealTiming != nil {
		setClauses = append(setClauses, fmt.Sprintf("meal_timing=$%d", i))
		args = append(args, *req.MealTiming)
		i++
	}
	if req.Systolic != nil {
		setClauses = append(setClauses, fmt.Sprintf("systolic=$%d", i))
		args = append(args, *req.Systolic)
		i++
	}
	if req.Diastolic != nil {
		setClauses = append(setClauses, fmt.Sprintf("diastolic=$%d", i))
		args = append(args, *req.Diastolic)
		i++
	}
	if req.Pulse != nil {
		setClauses = append(setClauses, fmt.Sprintf("pulse=$%d", i))
		args = append(args, *req.Pulse)
		i++
	}
	if req.Note != nil {
		setClauses = append(setClauses, fmt.Sprintf("note=$%d", i))
		args = append(args, *req.Note)
		i++
	}
	if req.RecordedAt != nil {
		setClauses = append(setClauses, fmt.Sprintf("recorded_at=$%d", i))
		args = append(args, *req.RecordedAt)
		i++
	}

	set := ""
	for j, s := range setClauses {
		if j > 0 {
			set += ", "
		}
		set += s
	}

	args = append(args, recordID)
	query := fmt.Sprintf(`UPDATE dm_record SET %s WHERE id=$%d`, set, i)
	_, err = conn.DB.Exec(query, args...)
	return true, err
}
