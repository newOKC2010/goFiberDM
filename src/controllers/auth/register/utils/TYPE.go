package registerUtils

type RegisterRequest struct {
	CID           string `json:"cid"`            // required: 13 หลัก
	FirstName     string `json:"first_name"`     // required
	LastName      string `json:"last_name"`      // required
	Gender        string `json:"gender"`         // required: 'ชาย' | 'หญิง'
	BirthDate     string `json:"birth_date"`     // required: DD-MM-YYYY
	Phone         string `json:"phone"`          // required
	Email         string `json:"email"`          // optional — ไม่กรอก = login ไม่ได้
	Role          string `json:"role"`           // required: 'patient' | 'staff'
	OTP           string `json:"otp"`            // optional — ใส่เฉพาะตอน verify ขั้นที่ 2 (claim บัญชี)
}

type Response struct {
	Success    bool   `json:"success"`
	Message    string `json:"message"`
	RequireOTP bool   `json:"require_otp,omitempty"` // true = ต้อง verify OTP ต่อ (claim บัญชี)
}
