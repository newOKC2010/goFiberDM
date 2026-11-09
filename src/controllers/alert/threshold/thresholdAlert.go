package thresholdAlert

import (
	"fmt"
	"log"

	conn "dm_backend/src/database"
	emailAlert "dm_backend/src/controllers/alert/email"
	mophAlert "dm_backend/src/controllers/alert/moph"
)

type StaffRecipient struct {
	Email string
	CID   string
}

type AlertInfo struct {
	PatientCID   string
	BloodSugar   *float64
	Systolic     *int
	Diastolic    *int
	RecordedAt   string
	RecorderName string
}

func getRecipients() ([]StaffRecipient, error) {
	rows, err := conn.DB.Query(
		`SELECT email, COALESCE(cid,'') FROM dm_staff
		 WHERE role IN ('hospital','admin') AND is_active = true`,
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

func buildAlertMessages(info AlertInfo) []string {
	var msgs []string
	if info.BloodSugar != nil {
		if *info.BloodSugar < 70 {
			msgs = append(msgs, fmt.Sprintf("น้ำตาลต่ำ: %.1f mg/dL (เกณฑ์ < 70)", *info.BloodSugar))
		} else if *info.BloodSugar > 200 {
			msgs = append(msgs, fmt.Sprintf("น้ำตาลสูง: %.1f mg/dL (เกณฑ์ > 200)", *info.BloodSugar))
		}
	}
	if info.Systolic != nil && info.Diastolic != nil {
		if *info.Systolic >= 140 || *info.Diastolic >= 90 {
			msgs = append(msgs, fmt.Sprintf("ความดันสูง: %d/%d mmHg (เกณฑ์ ≥140/90)", *info.Systolic, *info.Diastolic))
		}
	}
	return msgs
}

// Notify รันเป็น goroutine — ไม่ block response
func Notify(info AlertInfo) {
	go func() {
		alerts := buildAlertMessages(info)
		if len(alerts) == 0 {
			return
		}

		recipients, err := getRecipients()
		if err != nil || len(recipients) == 0 {
			log.Printf("[thresholdAlert] ไม่พบผู้รับ หรือ error: %v", err)
			return
		}

		for _, alert := range alerts {
			var cids []string
			for _, r := range recipients {
				// Email
				if err := emailAlert.SendThresholdAlert(r.Email, info.PatientCID, alert,
					fmt.Sprintf("%.1f", safeFloat(info)), info.RecordedAt, info.RecorderName); err != nil {
					log.Printf("[thresholdAlert] email error → %s: %v", r.Email, err)
				}
				if r.CID != "" {
					cids = append(cids, r.CID)
				}
			}
			// MOPH — ส่งทีเดียวทุก CID
			if len(cids) > 0 {
				mophAlert.SendMophThresholdAlert(cids, info.PatientCID, alert,
					alert, info.RecordedAt, info.RecorderName)
			}
		}
	}()
}

func safeFloat(info AlertInfo) float64 {
	if info.BloodSugar != nil {
		return *info.BloodSugar
	}
	return 0
}
