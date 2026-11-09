package patientViewService

import (
	"fmt"

	conn "dm_backend/src/database"
	utils "dm_backend/src/controllers/record/patient/view/utils"
)

func GetPatientCID(patientID int64) (string, error) {
	var cid string
	err := conn.DB.QueryRow(`SELECT cid FROM dm_patient WHERE id=$1`, patientID).Scan(&cid)
	return cid, err
}

func GetRecordByPatientCID(patientCID string, q utils.GetRecordQuery) ([]utils.RecordItem, int, error) {
	where := `WHERE patient_cid=$1 AND deleted_at IS NULL`
	args := []interface{}{patientCID}
	i := 2

	if q.DateFrom != "" {
		where += fmt.Sprintf(` AND recorded_at >= $%d::date`, i)
		args = append(args, q.DateFrom); i++
	}
	if q.DateTo != "" {
		where += fmt.Sprintf(` AND recorded_at < ($%d::date + INTERVAL '1 day')`, i)
		args = append(args, q.DateTo); i++
	}
	if q.TimeFrom != "" {
		where += fmt.Sprintf(` AND (recorded_at AT TIME ZONE 'Asia/Bangkok')::time >= $%d::time`, i)
		args = append(args, q.TimeFrom); i++
	}
	if q.TimeTo != "" {
		where += fmt.Sprintf(` AND (recorded_at AT TIME ZONE 'Asia/Bangkok')::time <= $%d::time`, i)
		args = append(args, q.TimeTo); i++
	}

	var total int
	if err := conn.DB.QueryRow(`SELECT COUNT(*) FROM dm_record `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (q.Page - 1) * q.Limit
	limitArgs := append(args, q.Limit, offset)
	rows, err := conn.DB.Query(
		`SELECT id, recorded_at::text, blood_sugar, meal_timing,
		        systolic, diastolic, pulse, recorder_type, note
		 FROM dm_record `+where+fmt.Sprintf(` ORDER BY recorded_at DESC LIMIT $%d OFFSET $%d`, i, i+1),
		limitArgs...,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []utils.RecordItem
	for rows.Next() {
		var r utils.RecordItem
		if err := rows.Scan(&r.ID, &r.RecordedAt, &r.BloodSugar, &r.MealTiming,
			&r.Systolic, &r.Diastolic, &r.Pulse, &r.RecorderType, &r.Note); err != nil {
			return nil, 0, err
		}
		list = append(list, r)
	}
	return list, total, nil
}
