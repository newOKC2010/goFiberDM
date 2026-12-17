package patientViewService

import (
	"fmt"
	"time"

	conn "dm_backend/src/database"
	utils "dm_backend/src/controllers/record/patient/view/utils"
)

// GetRecords — ดึง record ทั้งหมดของ patient (ทั้งที่ตัวเองกรอกและ staff กรอกให้)
func GetRecords(userID int64, f utils.Filter) ([]utils.RecordRow, int, error) {
	where := "r.user_id=$1 AND r.deleted_at IS NULL"
	args := []interface{}{userID}
	n := 2
	add := func(cond string, v interface{}) {
		where += fmt.Sprintf(cond, n)
		args = append(args, v)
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
		`SELECT COUNT(*) FROM dm_record r WHERE `+where, args...,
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
			u.first_name || ' ' || u.last_name AS recorded_by
		FROM dm_record r
		JOIN dm_user u ON u.id = r.recorded_by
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
			&row.RecordedBy,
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
