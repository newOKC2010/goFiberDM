package communityCheckUtils

type PatientInfo struct {
	CID       string `json:"cid"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Gender    string `json:"gender"`
	BirthDate string `json:"birth_date"`
	Age       int    `json:"age"`
	Phone     string `json:"phone"`
}

type CheckResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Patient *PatientInfo `json:"patient,omitempty"`
}
