package staffAuthService

import (
	"time"

	authShared "dm_backend/src/controllers/auth/shared"
	conn "dm_backend/src/database/connection"
	loadEnv "dm_backend/src/loadenv"
)

func SaveToken(staffID int64, token string) error {
	sec := authShared.GetExpiresInSeconds(loadEnv.LoadJWT().ExpireIn, 3600)
	expiresAt := time.Now().Add(time.Duration(sec) * time.Second)
	_, err := conn.DB.Exec(
		`INSERT INTO dm_staff_token (staff_id, token, expires_at, login_last)
		 VALUES ($1,$2,$3,NOW())
		 ON CONFLICT (staff_id) DO UPDATE SET token=$2, expires_at=$3, login_last=NOW()`,
		staffID, token, expiresAt,
	)
	return err
}
