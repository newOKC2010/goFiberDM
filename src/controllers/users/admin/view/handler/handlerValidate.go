package adminViewHandler

import (
	"strings"

	utils "dm_backend/src/controllers/users/admin/view/utils"
)

var validRoles = map[string]bool{"patient": true, "staff": true}

// ParseFilters — name/role/status (ค่าว่าง = ไม่กรอง)
func ParseFilters(name, role, status string) (utils.Filter, string) {
	var f utils.Filter
	name = strings.TrimSpace(name)
	role = strings.ToLower(strings.TrimSpace(role))
	if role != "" && !validRoles[role] {
		return f, "role ต้องเป็น patient หรือ staff"
	}
	f.Name, f.Role = name, role
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "":
	case "true":
		t := true
		f.IsActive = &t
	case "false":
		v := false
		f.IsActive = &v
	default:
		return f, "status ต้องเป็น true หรือ false"
	}
	return f, ""
}
