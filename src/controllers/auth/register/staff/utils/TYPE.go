package registerStaffUtils

type RegisterRequest struct {
	CID          string `json:"cid"`           // optional
	FirstName    string `json:"first_name"`    // required
	LastName     string `json:"last_name"`     // required
	FacilityCode string `json:"facility_code"` // required — '11301' → hospital
	FacilityName string `json:"facility_name"` // required
	Email        string `json:"email"`         // required
}

type Response struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}
