package communityAddService

import (
	conn "dm_backend/src/database"
	utils "dm_backend/src/controllers/record/community/add/utils"
)

func GetStaffCID(staffID int64) (string, error) {
	var cid string
	err := conn.DB.QueryRow(`SELECT cid FROM dm_staff WHERE id=$1`, staffID).Scan(&cid)
	return cid, err
}

// ตรวจ CID ว่าอยู่ใน dm_staff ไหม
func CIDExistsInStaff(cid string) (bool, error) {
	var exists bool
	err := conn.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM dm_staff WHERE cid=$1)`, cid).Scan(&exists)
	return exists, err
}

// ตรวจ CID ว่าอยู่ใน dm_patient ไหม
func CIDExistsInPatient(cid string) (bool, error) {
	var exists bool
	err := conn.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM dm_patient WHERE cid=$1)`, cid).Scan(&exists)
	return exists, err
}

func AddRecord(staffID int64, patientCID string, recorderType string, req utils.AddRecordRequest) (int64, error) {
	var id int64
	args := []interface{}{patientCID, staffID, req.BloodSugar, req.MealTiming, req.Systolic, req.Diastolic, req.Pulse, req.Note, recorderType}

	var query string
	if req.RecordedAt != nil && *req.RecordedAt != "" {
		query = `INSERT INTO dm_record
			(patient_cid, staff_id, blood_sugar, meal_timing, systolic, diastolic, pulse, note, recorder_type, recorded_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
			RETURNING id`
		args = append(args, *req.RecordedAt)
	} else {
		query = `INSERT INTO dm_record
			(patient_cid, staff_id, blood_sugar, meal_timing, systolic, diastolic, pulse, note, recorder_type)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
			RETURNING id`
	}
	err := conn.DB.QueryRow(query, args...).Scan(&id)
	return id, err
}
