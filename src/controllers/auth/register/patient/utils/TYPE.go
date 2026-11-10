package registerPatientUtils

type RegisterRequest struct {
	CID       string `json:"cid"`        // required: 13 หลัก
	FirstName string `json:"first_name"` // required
	LastName  string `json:"last_name"`  // required
	Gender    string `json:"gender"`     // required: 'ชาย' | 'หญิง' | 'อื่นๆ'
	BirthDate string `json:"birth_date"` // required: YYYY-MM-DD
	Age       int    `json:"age"`        // required: อายุ (ปี)
	Phone     string `json:"phone"`      // required
	Email     string `json:"email"`      // required
}

type Response struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}
