package staffAuthService

import (
	conn "dm_backend/src/database/connection"
	utils "dm_backend/src/controllers/auth/staff/utils"
)

func GetStaffByEmail(email string) (*utils.Staff, error) {
	var s utils.Staff
	err := conn.DB.QueryRow(
		`SELECT id, cid, email, first_name, last_name, role, is_active, otp_code, otp_expires_at
		 FROM dm_staff WHERE LOWER(email) = LOWER($1)`, email,
	).Scan(&s.ID, &s.CID, &s.Email, &s.FirstName, &s.LastName, &s.Role, &s.IsActive, &s.OtpCode, &s.OtpExpiresAt)
	if err != nil {
		return nil, err
	}
	return &s, nil
}
