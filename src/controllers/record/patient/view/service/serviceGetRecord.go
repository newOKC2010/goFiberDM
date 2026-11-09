package patientViewService

import (
	conn "dm_backend/src/database"
	utils "dm_backend/src/controllers/record/patient/view/utils"
)

func GetRecordByPatientID(patientID int64, page, limit int) ([]utils.RecordItem, int, error) {
	var total int
	err := conn.DB.QueryRow(
		`SELECT COUNT(*) FROM dm_record WHERE patient_id=$1 AND deleted_at IS NULL`, patientID,
	).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	rows, err := conn.DB.Query(
		`SELECT id, recorded_at::text, blood_sugar, meal_timing,
		        systolic, diastolic, pulse, recorder_type, note
		 FROM dm_record
		 WHERE patient_id=$1 AND deleted_at IS NULL
		 ORDER BY recorded_at DESC
		 LIMIT $2 OFFSET $3`,
		patientID, limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []utils.RecordItem
	for rows.Next() {
		var r utils.RecordItem
		if err := rows.Scan(
			&r.ID, &r.RecordedAt, &r.BloodSugar, &r.MealTiming,
			&r.Systolic, &r.Diastolic, &r.Pulse, &r.RecorderType, &r.Note,
		); err != nil {
			return nil, 0, err
		}
		list = append(list, r)
	}
	return list, total, nil
}
