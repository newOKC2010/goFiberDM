package adminUtils

type StaffPending struct {
	ID           int64   `json:"id"`
	CID          *string `json:"cid"`
	FirstName    string  `json:"first_name"`
	LastName     string  `json:"last_name"`
	Role         string  `json:"role"`
	FacilityCode string  `json:"facility_code"`
	FacilityName string  `json:"facility_name"`
	Email        string  `json:"email"`
	IsActive     bool    `json:"is_active"`
	CreatedAt    string  `json:"created_at"`
}

type GetPendingQuery struct {
	Page   int    `query:"page"`
	Limit  int    `query:"limit"`
	Search string `query:"search"`
}

type GetPendingResponse struct {
	Success bool           `json:"success"`
	Message string         `json:"message"`
	Data    []StaffPending `json:"data"`
	Total   int            `json:"total"`
}

type UpdateStatusRequest struct {
	IsActive bool `json:"is_active"`
}

type Response struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}
