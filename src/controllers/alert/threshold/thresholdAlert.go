package thresholdAlert

import (
	"database/sql"
	"fmt"
	"log"
	"strings"
	"time"

	conn "dm_backend/src/database"
	emailAlert "dm_backend/src/controllers/alert/email"
	mophAlert "dm_backend/src/controllers/alert/moph"
	loadEnv "dm_backend/src/loadenv"
)

type StaffRecipient struct {
	Email string
	CID   string
}

// AlertInfo — ค่าที่เพิ่งบันทึก (ส่งเฉพาะที่มี)
type AlertInfo struct {
	UserID     int64 // ผู้ป่วย (เจ้าของข้อมูล)
	RecorderID int64 // ผู้กรอก — 0 หรือ = UserID คือผู้ป่วยกรอกเอง
	BloodSugar *int
	MealTiming *string
	Systolic   *int
	Diastolic  *int
	RecordedAt time.Time
}

type abnormal struct {
	kind  string // "น้ำตาลสูง" / "น้ำตาลต่ำ" / "ความดันสูง"
	value string // "250 mg/dL (เกณฑ์ > 200)"
}

func getRecipients() ([]StaffRecipient, error) {
	rows, err := conn.DB.Query(
		`SELECT COALESCE(email,''), COALESCE(cid,'') FROM dm_user
		 WHERE role = 'admin' AND is_active = true`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []StaffRecipient
	for rows.Next() {
		var r StaffRecipient
		rows.Scan(&r.Email, &r.CID)
		list = append(list, r)
	}
	return list, nil
}

// getPatientDesc → "สมชาย ใจดี (อายุ 34 ปี, CID 1234567890123)"
func getPatientDesc(userID int64) string {
	var cid, fname, lname string
	var birth sql.NullTime
	err := conn.DB.QueryRow(
		`SELECT cid, first_name, last_name, birth_date FROM dm_user WHERE id=$1`, userID,
	).Scan(&cid, &fname, &lname, &birth)
	if err != nil {
		return fmt.Sprintf("user_id %d", userID)
	}
	desc := fmt.Sprintf("%s %s", fname, lname)
	if birth.Valid {
		desc += fmt.Sprintf(" (อายุ %d ปี)", age(birth.Time))
	}
	return desc + ", CID " + cid
}

// getNameDesc → "สมชาย ใจดี" (สำหรับแสดงชื่อผู้กรอก)
func getNameDesc(userID int64) string {
	var fname, lname string
	if err := conn.DB.QueryRow(
		`SELECT first_name, last_name FROM dm_user WHERE id=$1`, userID,
	).Scan(&fname, &lname); err != nil {
		return fmt.Sprintf("user_id %d", userID)
	}
	return fname + " " + lname
}

func age(b time.Time) int {
	now := time.Now()
	a := now.Year() - b.Year()
	if now.YearDay() < b.YearDay() {
		a--
	}
	return a
}

func buildAlerts(info AlertInfo) []abnormal {
	th := loadEnv.LoadThreshold()
	meal := ""
	if info.MealTiming != nil {
		switch *info.MealTiming {
		case "before_meal":
			meal = " ก่อนอาหาร"
		case "after_meal":
			meal = " หลังอาหาร"
		}
	}
	var out []abnormal
	if info.BloodSugar != nil {
		if *info.BloodSugar < th.SugarLow {
			out = append(out, abnormal{"น้ำตาลต่ำ", fmt.Sprintf("%d mg/dL%s (เกณฑ์ < %d)", *info.BloodSugar, meal, th.SugarLow)})
		} else if *info.BloodSugar > th.SugarHigh {
			out = append(out, abnormal{"น้ำตาลสูง", fmt.Sprintf("%d mg/dL%s (เกณฑ์ > %d)", *info.BloodSugar, meal, th.SugarHigh)})
		}
	}
	if info.Systolic != nil && info.Diastolic != nil {
		if *info.Systolic >= th.SystolicHigh || *info.Diastolic >= th.DiastolicHigh {
			out = append(out, abnormal{"ความดันสูง", fmt.Sprintf("%d/%d mmHg (เกณฑ์ ≥%d/%d)",
				*info.Systolic, *info.Diastolic, th.SystolicHigh, th.DiastolicHigh)})
		}
	}
	return out
}

// Notify รันเป็น goroutine — ไม่ block response
func Notify(info AlertInfo) {
	go func() {
		alerts := buildAlerts(info)
		if len(alerts) == 0 {
			return
		}

		recipients, err := getRecipients()
		if err != nil || len(recipients) == 0 {
			log.Printf("[thresholdAlert] ไม่พบผู้รับ หรือ error: %v", err)
			return
		}

		patient := getPatientDesc(info.UserID)
		recorder := patient
		if info.RecorderID != 0 && info.RecorderID != info.UserID {
			recorder = getNameDesc(info.RecorderID)
		}
		bkk, _ := time.LoadLocation("Asia/Bangkok")
		recordedAt := info.RecordedAt.In(bkk).Format("02-01-2006 เวลา 15:04 น.")

		// รวมทุก abnormal เป็น alert เดียว (1 record = 1 ข้อความ)
		var kinds, vals []string
		for _, a := range alerts {
			kinds = append(kinds, a.kind)
			vals = append(vals, a.value)
		}
		kind := strings.Join(kinds, " + ")
		value := strings.Join(vals, "\n")

		var cids []string
		for _, r := range recipients {
			if r.CID != "" {
				cids = append(cids, r.CID)
			}
			if r.Email == "" {
				continue
			}
			if err := emailAlert.SendThresholdAlert(r.Email, patient, kind, value, recordedAt, recorder); err != nil {
				log.Printf("[thresholdAlert] email error → %s: %v", r.Email, err)
			}
		}
		if len(cids) > 0 {
			mophAlert.SendMophThresholdAlert(cids, patient, kind, value, recordedAt, recorder)
		}
	}()
}
