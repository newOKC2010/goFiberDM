package dashboardService

import (
	"database/sql"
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

// GetPatients — ผู้ใช้ที่มี record อย่างน้อย 1 รายการ (ตัวเลือกใน dropdown)
func GetPatients() ([]utils.Patient, error) {
	rows, err := conn.DB.Query(`
		SELECT u.cid, u.first_name || ' ' || u.last_name
		FROM dm_user u
		WHERE EXISTS (SELECT 1 FROM dm_record r WHERE r.user_id = u.id AND r.deleted_at IS NULL)
		ORDER BY u.first_name, u.last_name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []utils.Patient{}
	for rows.Next() {
		var p utils.Patient
		if err := rows.Scan(&p.CID, &p.Name); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

// FindPatient — หาผู้ป่วยจาก cid (nil = ไม่พบ)
func FindPatient(cid string) (int64, *utils.Patient, error) {
	var id int64
	p := utils.Patient{CID: cid}
	err := conn.DB.QueryRow(
		`SELECT id, first_name || ' ' || last_name FROM dm_user WHERE cid = $1`, cid,
	).Scan(&id, &p.Name)
	if err == sql.ErrNoRows {
		return 0, nil, nil
	}
	if err != nil {
		return 0, nil, err
	}
	return id, &p, nil
}

// GetSelfPatient — ข้อมูลตัวเองสำหรับ non-admin ที่ดู trend ของตัวเอง
func GetSelfPatient(userID int64) (*utils.Patient, error) {
	p := utils.Patient{}
	err := conn.DB.QueryRow(
		`SELECT cid, first_name || ' ' || last_name FROM dm_user WHERE id = $1`, userID,
	).Scan(&p.CID, &p.Name)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// GetTrend — สรุปรายวันของผู้ป่วย 1 คน ช่วง from..to (ISO) — วันที่ไม่มี record ก็ส่งกลับ (count = 0)
func GetTrend(userID int64, from, to string) ([]utils.TrendRow, error) {
	rows, err := conn.DB.Query(`
		SELECT
			g.d::date,
			COUNT(r.id),
			ROUND(AVG(r.blood_sugar) FILTER (WHERE r.meal_timing = 'before_meal')::numeric, 1)::float8,
			ROUND(AVG(r.blood_sugar) FILTER (WHERE r.meal_timing = 'after_meal')::numeric, 1)::float8,
			ROUND(AVG(r.systolic)::numeric, 1)::float8,
			ROUND(AVG(r.diastolic)::numeric, 1)::float8,
			ROUND(AVG(r.weight)::numeric, 1)::float8,
			ROUND(AVG(r.waist)::numeric, 1)::float8,
			ROUND(AVG(r.height)::numeric, 1)::float8,
			-- BMI = น้ำหนักเฉลี่ยวันนั้น / (ส่วนสูงล่าสุดที่เคยบันทึก หน่วย m)^2
			ROUND(AVG(r.weight) / POWER((
				SELECT h.height FROM dm_record h
				WHERE h.user_id = $7 AND h.deleted_at IS NULL AND h.height IS NOT NULL
				ORDER BY h.recorded_at DESC LIMIT 1) / 100, 2), 1)::float8,
			COUNT(r.id) FILTER (WHERE `+abnormal+`)
		FROM generate_series($5::date, $6::date, interval '1 day') AS g(d)
		LEFT JOIN dm_record r ON r.recorded_at::date = g.d::date
			AND r.deleted_at IS NULL AND r.user_id = $7
		GROUP BY g.d
		ORDER BY g.d`, append(thresholdArgs(), from, to, userID)...)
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
			&t.AvgSystolic, &t.AvgDiastolic,
			&t.AvgWeight, &t.AvgWaist, &t.AvgHeight, &t.AvgBMI,
			&t.AbnormalCount,
		); err != nil {
			return nil, err
		}
		t.Date = d.Format("2006-01-02")
		list = append(list, t)
	}
	return list, rows.Err()
}

// GetTrendPoints — ทุกการวัดจริงในช่วง (น้ำตาล/ความดัน แสดงรายจุดตามเวลา ไม่เฉลี่ยรายวัน)
func GetTrendPoints(userID int64, from, to string) ([]utils.TrendPoint, error) {
	rows, err := conn.DB.Query(`
		SELECT recorded_at, blood_sugar, meal_timing, systolic, diastolic
		FROM dm_record
		WHERE user_id = $1 AND deleted_at IS NULL
			AND recorded_at::date BETWEEN $2::date AND $3::date
		ORDER BY recorded_at`, userID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []utils.TrendPoint{}
	for rows.Next() {
		var p utils.TrendPoint
		var at time.Time
		if err := rows.Scan(&at, &p.BloodSugar, &p.MealTiming, &p.Systolic, &p.Diastolic); err != nil {
			return nil, err
		}
		p.At = at.Format("2006-01-02 15:04")
		list = append(list, p)
	}
	return list, rows.Err()
}
