package patientAuthUtils

import "time"

type Patient struct {
	ID           int64
	CID          *string
	Email        string
	FirstName    string
	LastName     string
	IsActive     bool
	OtpCode      *string
	OtpExpiresAt *time.Time
}

type Response struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

type VerifyResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Token   string `json:"token,omitempty"`
	Role    string `json:"role,omitempty"`
}
