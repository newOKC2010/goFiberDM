package staffViewService

import (
	"fmt"
	"time"

	conn "dm_backend/src/database"
	utils "dm_backend/src/controllers/record/patient/view/utils"
	staffViewUtils "dm_backend/src/controllers/record/staffAdmin/view/utils"
)

// GetRecords — ดึง record ตาม filter
// mineOnly=true → เฉพาะที่ userID บันทึกให้คนอื่น (recorded_by=me AND user_id!=me)
func GetRecords(f utils.Filter, mineOnly bool, userID int64) ([]utils.RecordRow, int, error) {
	where := "r.deleted_at IS NULL"
	args := []interface{}{}
	n := 1
	if mineOnly {
		where += fmt.Sprintf(" AND r.recorded_by = $%d AND r.user_id <> $%d", n, n)
		args = append(args, userID)
		n++
	}
	add := func(cond string, v interface{}) {
		where += fmt.Sprintf(cond, n)
		args = append(args, v)
		n++
	}
	if f.CID != "" {
		add(" AND p.cid = $%d", f.CID)
	}
	if f.Name != "" {
		where += fmt.Sprintf(" AND (p.first_name ILIKE $%d OR p.last_name ILIKE $%d)", n, n)
		args = append(args, "%"+f.Name+"%")
		n++
	}
	if f.DateFrom != "" {
		add(" AND r.recorded_at::date >= $%d", f.DateFrom)
	}
	if f.DateTo != "" {
		add(" AND r.recorded_at::date <= $%d", f.DateTo)
	}
	if f.TimeFrom != "" {
		add(" AND r.recorded_at::time >= $%d", f.TimeFrom)
	}
	if f.TimeTo != "" {
		add(" AND r.recorded_at::time <= $%d", f.TimeTo)
	}
	if f.MealTiming != "" {
		add(" AND r.meal_timing = $%d", f.MealTiming)
	}

	var total int
	if err := conn.DB.QueryRow(
		`SELECT COUNT(*) FROM dm_record r
		 JOIN dm_user p ON p.id = r.user_id
		 WHERE `+where, args...,
	).Scan(&total); err != nil {
		return nil, 0, err
	}

	args = append(args, f.Limit, f.Offset)
	rows, err := conn.DB.Query(`
		SELECT
			r.id, r.recorded_at,
			r.blood_sugar, r.meal_timing,
			r.systolic, r.diastolic, r.pulse,
			r.weight, r.waist, r.height, r.note,
			rec.first_name || ' ' || rec.last_name AS recorded_by,
			p.first_name || ' ' || p.last_name  AS patient_name,
			p.cid AS patient_cid
		FROM dm_record r
		JOIN dm_user p   ON p.id   = r.user_id
		JOIN dm_user rec ON rec.id = r.recorded_by
		WHERE `+where+fmt.Sprintf(`
		ORDER BY r.recorded_at DESC
		LIMIT $%d OFFSET $%d`, n, n+1), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []utils.RecordRow
	for rows.Next() {
		var row utils.RecordRow
		var recAt time.Time
		if err := rows.Scan(
			&row.ID, &recAt,
			&row.BloodSugar, &row.MealTiming,
			&row.Systolic, &row.Diastolic, &row.Pulse,
			&row.Weight, &row.Waist, &row.Height, &row.Note,
			&row.RecordedBy, &row.PatientName, &row.PatientCID,
		); err != nil {
			return nil, 0, err
		}
		row.RecordedAt = recAt.Format(time.RFC3339)
		list = append(list, row)
	}
	if list == nil {
		list = []utils.RecordRow{}
	}
	return list, total, nil
}

// GetActivePatients — ผู้ป่วยที่ใช้งานทั้งหมด (ตัวเลือกในฟอร์มบันทึก)
func GetActivePatients() ([]staffViewUtils.PatientOption, error) {
	rows, err := conn.DB.Query(`
		SELECT cid, first_name || ' ' || last_name
		FROM dm_user
		WHERE role = 'patient' AND is_active
		ORDER BY first_name, last_name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []staffViewUtils.PatientOption{}
	for rows.Next() {
		var p staffViewUtils.PatientOption
		if err := rows.Scan(&p.CID, &p.Name); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}
