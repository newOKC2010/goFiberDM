package adminApproveHandler

import (
	"strconv"
	"strings"

	utils "dm_backend/src/controllers/users/admin/approve/utils"
)

// Validate — ต้องส่ง is_active หรือ role อย่างน้อย 1 อย่าง (role เปลี่ยนได้แค่ patient/staff)
func Validate(req *utils.ApproveRequest) string {
	req.Role = strings.ToLower(strings.TrimSpace(req.Role))
	if req.IsActive == nil && req.Role == "" {
		return "กรุณาระบุ is_active (true/false) หรือ role (patient/staff)"
	}
	if req.Role != "" && req.Role != "patient" && req.Role != "staff" {
		return "role เปลี่ยนได้เฉพาะ patient หรือ staff"
	}
	return ""
}

func ParseID(s string) (int64, bool) {
	id, err := strconv.ParseInt(s, 10, 64)
	return id, err == nil && id > 0
}
