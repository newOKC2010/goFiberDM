package staffAuthService

import (
	conn "dm_backend/src/database/connection"
	utils "dm_backend/src/controllers/auth/staff/utils"
)

func GetStaffByCID(cid string) (*utils.Staff, error) {
	var s utils.Staff
	err := conn.DB.QueryRow(
		`SELECT id, cid, first_name, last_name, role, is_active, otp_code, otp_expires_at
		 FROM dm_staff WHERE cid = $1`, cid,
	).Scan(&s.ID, &s.CID, &s.FirstName, &s.LastName, &s.Role, &s.IsActive, &s.OtpCode, &s.OtpExpiresAt)
	if err != nil {
		return nil, err
	}
	return &s, nil
}
