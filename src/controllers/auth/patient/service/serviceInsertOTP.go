package patientAuthService

import (
	"time"

	authShared "dm_backend/src/controllers/auth/shared"
	conn "dm_backend/src/database/connection"
	loadEnv "dm_backend/src/loadenv"
)

func SaveOTP(email, otpCode string) error {
	sec := authShared.GetExpiresInSeconds(loadEnv.LoadOTPExpiresIn(), 300)
	expiresAt := time.Now().Add(time.Duration(sec) * time.Second)
	_, err := conn.DB.Exec(
		`UPDATE dm_patient SET otp_code=$1, otp_expires_at=$2, updated_at=NOW()
		 WHERE LOWER(email)=LOWER($3) AND is_active=true`,
		otpCode, expiresAt, email,
	)
	return err
}
