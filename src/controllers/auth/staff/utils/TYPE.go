package staffAuthUtils

import "time"

type Staff struct {
	ID           int64
	CID          *string
	Email        string
	FirstName    string
	LastName     string
	Role         string // 'community' | 'hospital'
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
