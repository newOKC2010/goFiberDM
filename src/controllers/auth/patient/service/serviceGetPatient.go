package patientAuthService

import (
	conn "dm_backend/src/database/connection"
	utils "dm_backend/src/controllers/auth/patient/utils"
)

func GetPatientByCID(cid string) (*utils.Patient, error) {
	var p utils.Patient
	err := conn.DB.QueryRow(
		`SELECT id, cid, first_name, last_name, is_active, otp_code, otp_expires_at
		 FROM dm_patient WHERE cid = $1`, cid,
	).Scan(&p.ID, &p.CID, &p.FirstName, &p.LastName, &p.IsActive, &p.OtpCode, &p.OtpExpiresAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}
