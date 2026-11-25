package adminApproveUtils

// ApproveRequest — body ที่ admin ส่งมาเปลี่ยนสถานะ/role ผู้ใช้ (อย่างน้อย 1 อย่าง)
type ApproveRequest struct {
	IsActive *bool  `json:"is_active"`
	Role     string `json:"role"` // 'patient' | 'staff' เท่านั้น
}

type Response struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}
