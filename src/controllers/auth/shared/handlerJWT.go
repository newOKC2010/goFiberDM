package authShared

import (
	"time"

	"github.com/golang-jwt/jwt/v5"

	loadEnv "dm_backend/src/loadenv"
)

type DMClaims struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
	Role  string `json:"role"` // 'patient' | 'community' | 'hospital'
	jwt.RegisteredClaims
}

func GenerateJWT(id int64, email, role string) (string, error) {
	cfg := loadEnv.LoadJWT()
	sec := GetExpiresInSeconds(cfg.ExpireIn, 3600)
	claims := DMClaims{
		ID:    id,
		Email: email,
		Role:  role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Second * time.Duration(sec))),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(cfg.Secret))
}

func ValidateJWT(tokenStr string) (*DMClaims, error) {
	cfg := loadEnv.LoadJWT()
	token, err := jwt.ParseWithClaims(tokenStr, &DMClaims{}, func(t *jwt.Token) (interface{}, error) {
		return []byte(cfg.Secret), nil
	})
	if err != nil || !token.Valid {
		return nil, err
	}
	return token.Claims.(*DMClaims), nil
}
