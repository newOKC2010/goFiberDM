package dashboardService

import (
	"fmt"

	conn "dm_backend/src/database"
	utils "dm_backend/src/controllers/record/dashboard/utils"
)

// buildWhere สร้าง WHERE clause + args จาก filter (ไม่มี $1 นำ)
func buildWhere(q utils.QueryFilter) (string, []interface{}) {
	where := `WHERE deleted_at IS NULL`
	args := []interface{}{}
	i := 1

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
	return where, args
}

func GetSummary(q utils.QueryFilter) (utils.SummaryStat, error) {
	where, args := buildWhere(q)
	var s utils.SummaryStat

	conn.DB.QueryRow(`SELECT COUNT(*), COUNT(DISTINCT patient_cid) FROM dm_record `+where, args...).
		Scan(&s.TotalRecords, &s.UniquePatients)

	rows, err := conn.DB.Query(
		`SELECT recorder_type, COUNT(*) FROM dm_record `+where+` GROUP BY recorder_type`, args...)
	if err != nil { return s, err }
	defer rows.Close()
	for rows.Next() {
		var r utils.RecorderTypeStat
		rows.Scan(&r.RecorderType, &r.Count)
		s.ByRecorderType = append(s.ByRecorderType, r)
	}
	if s.ByRecorderType == nil { s.ByRecorderType = []utils.RecorderTypeStat{} }
	return s, nil
}

func GetBloodSugar(q utils.QueryFilter) (utils.BloodSugarStat, error) {
	where, args := buildWhere(q)
	bsWhere := where + ` AND blood_sugar IS NOT NULL`
	var s utils.BloodSugarStat

	conn.DB.QueryRow(
		`SELECT AVG(blood_sugar), MAX(blood_sugar), MIN(blood_sugar)
		 FROM dm_record `+bsWhere, args...).Scan(&s.Avg, &s.Max, &s.Min)

	rows, err := conn.DB.Query(
		`SELECT COALESCE(meal_timing,''), AVG(blood_sugar), MAX(blood_sugar), MIN(blood_sugar)
		 FROM dm_record `+bsWhere+` AND meal_timing IS NOT NULL
		 GROUP BY meal_timing`, args...)
	if err != nil { return s, err }
	defer rows.Close()
	for rows.Next() {
		var m utils.BloodSugarByMeal
		rows.Scan(&m.MealTiming, &m.Avg, &m.Max, &m.Min)
		s.ByMeal = append(s.ByMeal, m)
	}
	if s.ByMeal == nil { s.ByMeal = []utils.BloodSugarByMeal{} }

	conn.DB.QueryRow(
		`SELECT
		   COUNT(*) FILTER (WHERE blood_sugar < 70),
		   COUNT(*) FILTER (WHERE blood_sugar BETWEEN 70 AND 200),
		   COUNT(*) FILTER (WHERE blood_sugar > 200)
		 FROM dm_record `+bsWhere, args...).
		Scan(&s.Range.Low, &s.Range.Normal, &s.Range.High)

	return s, nil
}

func GetBP(q utils.QueryFilter) (utils.BPStat, error) {
	where, args := buildWhere(q)
	bpWhere := where + ` AND systolic IS NOT NULL AND diastolic IS NOT NULL`
	var s utils.BPStat

	conn.DB.QueryRow(
		`SELECT AVG(systolic), AVG(diastolic),
		        COUNT(*) FILTER (WHERE systolic >= 140 OR diastolic >= 90),
		        COUNT(*) FILTER (WHERE systolic < 140 AND diastolic < 90)
		 FROM dm_record `+bpWhere, args...).
		Scan(&s.AvgSystolic, &s.AvgDiastolic, &s.Hypertension, &s.Normal)

	return s, nil
}

func GetTrend(q utils.QueryFilter) ([]utils.TrendItem, error) {
	where, args := buildWhere(q)
	rows, err := conn.DB.Query(
		`SELECT (recorded_at AT TIME ZONE 'Asia/Bangkok')::date::text,
		        COUNT(*),
		        AVG(blood_sugar)
		 FROM dm_record `+where+`
		 GROUP BY (recorded_at AT TIME ZONE 'Asia/Bangkok')::date
		 ORDER BY 1`, args...)
	if err != nil { return nil, err }
	defer rows.Close()

	var list []utils.TrendItem
	for rows.Next() {
		var t utils.TrendItem
		rows.Scan(&t.Date, &t.RecordCount, &t.AvgBloodSugar)
		list = append(list, t)
	}
	if list == nil { list = []utils.TrendItem{} }
	return list, nil
}
