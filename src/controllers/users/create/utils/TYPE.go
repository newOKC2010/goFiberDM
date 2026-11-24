package usersCreateUtils

type CreateRequest struct {
	CID       string `json:"cid"`        // required: 13 หลัก
	FirstName string `json:"first_name"` // required
	LastName  string `json:"last_name"`  // required
	Gender    string `json:"gender"`     // required: 'ชาย' | 'หญิง'
	BirthDate string `json:"birth_date"` // required: DD-MM-YYYY
	Phone     string `json:"phone"`      // required: 10 หลัก
	Email     string `json:"email"`      // optional — ปกติ staff ไม่ใส่
}

type Response struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}
