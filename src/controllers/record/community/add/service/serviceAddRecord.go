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

// ตรวจ CID ว่าเป็นเจ้าหน้าที่ที่ยังใช้งานอยู่ไหม (staff ที่ถูกปิดใช้งาน = ย้ายเป็น patient แล้ว)
func CIDExistsInStaff(cid string) (bool, error) {
	var exists bool
	err := conn.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM dm_staff WHERE cid=$1 AND is_active=true)`, cid).Scan(&exists)
	return exists, err
}

// ตรวจ CID ว่าอยู่ใน dm_patient ไหม
func CIDExistsInPatient(cid string) (bool, error) {
	var exists bool
	err := conn.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM dm_patient WHERE cid=$1)`, cid).Scan(&exists)
	return exists, err
}

// ตรวจว่า patient (CID นี้) มี email ไหม — ถ้ามี email แสดงว่าลงทะเบียนแล้ว
func PatientHasEmail(cid string) (bool, error) {
	var hasEmail bool
	err := conn.DB.QueryRow(
		`SELECT EXISTS(SELECT 1 FROM dm_patient WHERE cid=$1 AND email IS NOT NULL AND email != '')`, cid,
	).Scan(&hasEmail)
	return hasEmail, err
}

// InsertPatientInfo สร้าง patient row พร้อมข้อมูล (email = NULL) สำหรับกรณีที่ staff บันทึกให้ก่อนลงทะเบียน
func InsertPatientInfo(cid, firstName, lastName, gender, birthDate, phone string, age int) error {
	_, err := conn.DB.Exec(
		`INSERT INTO dm_patient (cid, first_name, last_name, gender, birth_date, age, phone)
		 VALUES ($1,$2,$3,$4,$5,$6,$7)
		 ON CONFLICT (cid) DO NOTHING`,
		cid, firstName, lastName, gender, birthDate, age, phone,
	)
	return err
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
