package adminViewService

import (
	"fmt"

	conn "dm_backend/src/database"
	utils "dm_backend/src/controllers/record/admin/view/utils"
)

// GetAllRecords — admin เห็นทุก record ที่ไม่ถูกลบ + filter search/date/time
func GetAllRecords(q utils.GetRecordQuery) ([]utils.RecordItem, int, error) {
	where := `WHERE r.deleted_at IS NULL`
	var args []interface{}
	i := 1

	if q.Search != "" {
		where += fmt.Sprintf(` AND (p.first_name ILIKE $%d OR p.last_name ILIKE $%d OR r.patient_cid ILIKE $%d)`, i, i, i)
		args = append(args, "%"+q.Search+"%")
		i++
	}
	if q.DateFrom != "" {
		where += fmt.Sprintf(` AND r.recorded_at >= $%d::date`, i)
		args = append(args, q.DateFrom); i++
	}
	if q.DateTo != "" {
		where += fmt.Sprintf(` AND r.recorded_at < ($%d::date + INTERVAL '1 day')`, i)
		args = append(args, q.DateTo); i++
	}
	if q.TimeFrom != "" {
		where += fmt.Sprintf(` AND (r.recorded_at AT TIME ZONE 'Asia/Bangkok')::time >= $%d::time`, i)
		args = append(args, q.TimeFrom); i++
	}
	if q.TimeTo != "" {
		where += fmt.Sprintf(` AND (r.recorded_at AT TIME ZONE 'Asia/Bangkok')::time <= $%d::time`, i)
		args = append(args, q.TimeTo); i++
	}

	base := `FROM dm_record r
	         LEFT JOIN dm_patient p ON p.cid = r.patient_cid
	         LEFT JOIN dm_staff s ON s.id = r.staff_id `

	var total int
	if err := conn.DB.QueryRow(`SELECT COUNT(*) `+base+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (q.Page - 1) * q.Limit
	limitArgs := append(args, q.Limit, offset)
	rows, err := conn.DB.Query(
		`SELECT r.id, r.patient_cid,
		        COALESCE(p.first_name || ' ' || p.last_name, r.patient_cid) AS patient_name,
		        NULLIF(COALESCE(s.first_name || ' ' || s.last_name, ''), '') AS staff_name,
		        r.recorded_at::text, r.blood_sugar, r.meal_timing,
		        r.systolic, r.diastolic, r.pulse, r.recorder_type, r.note
		 `+base+where+fmt.Sprintf(` ORDER BY r.recorded_at DESC LIMIT $%d OFFSET $%d`, i, i+1),
		limitArgs...,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []utils.RecordItem
	for rows.Next() {
		var r utils.RecordItem
		if err := rows.Scan(&r.ID, &r.PatientCID, &r.PatientName, &r.StaffName, &r.RecordedAt,
			&r.BloodSugar, &r.MealTiming, &r.Systolic, &r.Diastolic,
			&r.Pulse, &r.RecorderType, &r.Note); err != nil {
			return nil, 0, err
		}
		list = append(list, r)
	}
	return list, total, nil
}
