package adminViewUtils

// UserRow — 1 แถว dm_user ที่คืนให้ admin
type UserRow struct {
	ID        int64  `json:"id"`
	CID       string `json:"cid"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	IsActive  bool   `json:"is_active"`
	CreatedAt string `json:"created_at"`
}

// Filter — query params สำหรับคัดกรอง (ค่าว่าง/nil = ไม่กรอง)
type Filter struct {
	Limit    int
	Offset   int
	Name     string // ค้นบางส่วนของชื่อ-นามสกุล
	Role     string // 'patient' | 'staff' | 'admin'
	IsActive *bool  // status=true|false
}

type Response struct {
	Success bool      `json:"success"`
	Message string    `json:"message,omitempty"`
	Total   int       `json:"total"`
	Data    []UserRow `json:"data"`
}
