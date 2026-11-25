package dashboardService

import (
	"time"

	utils "dm_backend/src/controllers/dashboard/utils"
	recordUtils "dm_backend/src/controllers/record/patient/view/utils"
	conn "dm_backend/src/database"
	loadEnv "dm_backend/src/loadenv"
)

// abnormal — เงื่อนไขค่าเกินเกณฑ์ (เกณฑ์เดียวกับ threshold alert) ใช้ $1-$4
const abnormal = `(r.blood_sugar < $1 OR r.blood_sugar > $2 OR r.systolic >= $3 OR r.diastolic >= $4)`

func thresholdArgs() []interface{} {
	th := loadEnv.LoadThreshold()
	return []interface{}{th.SugarLow, th.SugarHigh, th.SystolicHigh, th.DiastolicHigh}
}

// GetSummary — การ์ดสรุป
func GetSummary() (*utils.Summary, error) {
	var s utils.Summary
	if err := conn.DB.QueryRow(`
		SELECT
			COUNT(*) FILTER (WHERE role = 'patient' AND is_active),
			COUNT(*) FILTER (WHERE role = 'patient' AND is_active IS NOT TRUE),
			COUNT(*) FILTER (WHERE role = 'staff' AND is_active),
			COUNT(*) FILTER (WHERE role = 'staff' AND is_active IS NOT TRUE)
		FROM dm_user`,
	).Scan(&s.PatientActive, &s.PatientInactive, &s.StaffActive, &s.StaffPending); err != nil {
		return nil, err
	}
	err := conn.DB.QueryRow(`
		SELECT
			COUNT(*) FILTER (WHERE r.recorded_at::date = CURRENT_DATE),
			COUNT(*) FILTER (WHERE r.recorded_at >= date_trunc('month', CURRENT_DATE)),
			COUNT(DISTINCT r.user_id) FILTER (WHERE r.recorded_at::date = CURRENT_DATE AND `+abnormal+`)
		FROM dm_record r
		WHERE r.deleted_at IS NULL`, thresholdArgs()...,
	).Scan(&s.RecordToday, &s.RecordMonth, &s.AbnormalPatientToday)
	return &s, err
}

// GetAbnormal — record ที่เกินเกณฑ์ล่าสุด limit รายการ
func GetAbnormal(limit int) ([]recordUtils.RecordRow, error) {
	rows, err := conn.DB.Query(`
		SELECT
			r.id, r.recorded_at,
			r.blood_sugar, r.meal_timing,
			r.systolic, r.diastolic, r.pulse, r.note,
			rec.first_name || ' ' || rec.last_name,
			p.first_name || ' ' || p.last_name,
			p.cid
		FROM dm_record r
		JOIN dm_user p   ON p.id   = r.user_id
		JOIN dm_user rec ON rec.id = r.recorded_by
		WHERE r.deleted_at IS NULL AND `+abnormal+`
		ORDER BY r.recorded_at DESC
		LIMIT $5`, append(thresholdArgs(), limit)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []recordUtils.RecordRow{}
	for rows.Next() {
		var row recordUtils.RecordRow
		var recAt time.Time
		if err := rows.Scan(
			&row.ID, &recAt,
			&row.BloodSugar, &row.MealTiming,
			&row.Systolic, &row.Diastolic, &row.Pulse, &row.Note,
			&row.RecordedBy, &row.PatientName, &row.PatientCID,
		); err != nil {
			return nil, err
		}
		row.RecordedAt = recAt.Format(time.RFC3339)
		list = append(list, row)
	}
	return list, rows.Err()
}

// GetTrend — สรุปรายวันช่วง from..to (ISO) — วันที่ไม่มี record ก็ส่งกลับ (count = 0)
func GetTrend(from, to string) ([]utils.TrendRow, error) {
	rows, err := conn.DB.Query(`
		SELECT
			g.d::date,
			COUNT(r.id),
			ROUND(AVG(r.blood_sugar) FILTER (WHERE r.meal_timing = 'before_meal')::numeric, 1)::float8,
			ROUND(AVG(r.blood_sugar) FILTER (WHERE r.meal_timing = 'after_meal')::numeric, 1)::float8,
			ROUND(AVG(r.systolic)::numeric, 1)::float8,
			ROUND(AVG(r.diastolic)::numeric, 1)::float8,
			COUNT(r.id) FILTER (WHERE `+abnormal+`)
		FROM generate_series($5::date, $6::date, interval '1 day') AS g(d)
		LEFT JOIN dm_record r ON r.recorded_at::date = g.d::date AND r.deleted_at IS NULL
		GROUP BY g.d
		ORDER BY g.d`, append(thresholdArgs(), from, to)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []utils.TrendRow{}
	for rows.Next() {
		var t utils.TrendRow
		var d time.Time
		if err := rows.Scan(
			&d, &t.RecordCount,
			&t.AvgSugarBefore, &t.AvgSugarAfter,
			&t.AvgSystolic, &t.AvgDiastolic, &t.AbnormalCount,
		); err != nil {
			return nil, err
		}
		t.Date = d.Format("2006-01-02")
		list = append(list, t)
	}
	return list, rows.Err()
}
