package communityViewService

import (
	"fmt"

	conn "dm_backend/src/database"
	utils "dm_backend/src/controllers/record/community/view/utils"
)

// GetStaffCID ดึง CID ของ staff (อาจเป็น NULL)
func GetStaffCID(staffID int64) (string, error) {
	var cid *string
	err := conn.DB.QueryRow(`SELECT cid FROM dm_staff WHERE id=$1`, staffID).Scan(&cid)
	if err != nil || cid == nil {
		return "", err
	}
	return *cid, nil
}

// GetRecordByStaffID — เห็น record ที่ตัวเองบันทึก + ที่เคยลงเองสมัยเป็น patient (ทุก role)
func GetRecordByStaffID(staffID int64, staffCID string, q utils.GetRecordQuery) ([]utils.RecordItem, int, error) {
	where := `WHERE (r.staff_id=$1 OR (r.patient_cid=$2 AND r.staff_id IS NULL)) AND r.deleted_at IS NULL`
	args := []interface{}{staffID, staffCID}
	i := 3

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

	var total int
	if err := conn.DB.QueryRow(
		`SELECT COUNT(*) FROM dm_record r `+where, args...,
	).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (q.Page - 1) * q.Limit
	limitArgs := append(args, q.Limit, offset)
	rows, err := conn.DB.Query(
		`SELECT r.id, r.patient_cid,
		        COALESCE(p.first_name || ' ' || p.last_name, r.patient_cid) AS patient_name,
		        r.recorded_at::text, r.blood_sugar, r.meal_timing,
		        r.systolic, r.diastolic, r.pulse, r.recorder_type, r.note
		 FROM dm_record r
		 LEFT JOIN dm_patient p ON p.cid = r.patient_cid
		 `+where+fmt.Sprintf(` ORDER BY r.recorded_at DESC LIMIT $%d OFFSET $%d`, i, i+1),
		limitArgs...,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []utils.RecordItem
	for rows.Next() {
		var r utils.RecordItem
		if err := rows.Scan(&r.ID, &r.PatientID, &r.PatientName, &r.RecordedAt,
			&r.BloodSugar, &r.MealTiming, &r.Systolic, &r.Diastolic,
			&r.Pulse, &r.RecorderType, &r.Note); err != nil {
			return nil, 0, err
		}
		list = append(list, r)
	}
	return list, total, nil
}
