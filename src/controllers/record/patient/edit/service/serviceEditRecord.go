package patientEditService

import (
	"fmt"

	conn "dm_backend/src/database"
	utils "dm_backend/src/controllers/record/patient/edit/utils"
)

func GetPatientCID(patientID int64) (string, error) {
	var cid string
	err := conn.DB.QueryRow(`SELECT cid FROM dm_patient WHERE id=$1`, patientID).Scan(&cid)
	return cid, err
}

func EditRecord(recordID int64, patientCID string, req utils.EditRecordRequest) (bool, error) {
	var ownerCID *string
	err := conn.DB.QueryRow(
		`SELECT patient_cid FROM dm_record WHERE id=$1 AND deleted_at IS NULL`, recordID,
	).Scan(&ownerCID)
	if err != nil {
		return false, nil
	}
	if ownerCID == nil || *ownerCID != patientCID {
		return false, fmt.Errorf("forbidden")
	}

	setClauses := []string{}
	args := []interface{}{}
	i := 1

	if req.BloodSugar != nil { setClauses = append(setClauses, fmt.Sprintf("blood_sugar=$%d", i)); args = append(args, *req.BloodSugar); i++ }
	if req.MealTiming != nil { setClauses = append(setClauses, fmt.Sprintf("meal_timing=$%d", i)); args = append(args, *req.MealTiming); i++ }
	if req.Systolic != nil   { setClauses = append(setClauses, fmt.Sprintf("systolic=$%d", i));   args = append(args, *req.Systolic);   i++ }
	if req.Diastolic != nil  { setClauses = append(setClauses, fmt.Sprintf("diastolic=$%d", i));  args = append(args, *req.Diastolic);  i++ }
	if req.Pulse != nil      { setClauses = append(setClauses, fmt.Sprintf("pulse=$%d", i));      args = append(args, *req.Pulse);      i++ }
	if req.Note != nil       { setClauses = append(setClauses, fmt.Sprintf("note=$%d", i));       args = append(args, *req.Note);       i++ }
	if req.RecordedAt != nil { setClauses = append(setClauses, fmt.Sprintf("recorded_at=$%d", i)); args = append(args, *req.RecordedAt); i++ }

	set := ""
	for j, s := range setClauses { if j > 0 { set += ", " }; set += s }
	args = append(args, recordID)
	_, err = conn.DB.Exec(fmt.Sprintf(`UPDATE dm_record SET %s WHERE id=$%d`, set, i), args...)
	return true, err
}
