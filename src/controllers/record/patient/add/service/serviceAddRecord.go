package patientAddService

import (
	conn "dm_backend/src/database"
	utils "dm_backend/src/controllers/record/patient/add/utils"
)

func GetPatientCID(patientID int64) (string, error) {
	var cid string
	err := conn.DB.QueryRow(`SELECT cid FROM dm_patient WHERE id=$1`, patientID).Scan(&cid)
	return cid, err
}

func AddRecord(patientCID string, req utils.AddRecordRequest) (int64, error) {
	var id int64
	args := []interface{}{patientCID, req.BloodSugar, req.MealTiming, req.Systolic, req.Diastolic, req.Pulse, req.Note}

	var query string
	if req.RecordedAt != nil && *req.RecordedAt != "" {
		query = `INSERT INTO dm_record
			(patient_cid, blood_sugar, meal_timing, systolic, diastolic, pulse, note, recorder_type, recorded_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,'self',$8)
			RETURNING id`
		args = append(args, *req.RecordedAt)
	} else {
		query = `INSERT INTO dm_record
			(patient_cid, blood_sugar, meal_timing, systolic, diastolic, pulse, note, recorder_type)
			VALUES ($1,$2,$3,$4,$5,$6,$7,'self')
			RETURNING id`
	}
	err := conn.DB.QueryRow(query, args...).Scan(&id)
	return id, err
}
