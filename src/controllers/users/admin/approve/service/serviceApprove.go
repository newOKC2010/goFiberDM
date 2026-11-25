package adminApproveService

import (
	"database/sql"
	"errors"
	"fmt"

	conn "dm_backend/src/database"
	utils "dm_backend/src/controllers/users/admin/approve/utils"
)

// ErrAdminTarget — เปลี่ยน role ของ admin คนอื่นไม่ได้
var ErrAdminTarget = errors.New("admin target")

// UpdateUser — เปลี่ยนสถานะ/role ผู้ใช้ (แก้ตัวเองไม่ได้, เปลี่ยน role ของ admin ไม่ได้)
// return (found, name, email, cid)
func UpdateUser(adminID, userID int64, req utils.ApproveRequest) (bool, string, string, string, error) {
	if req.Role != "" {
		var cur string
		err := conn.DB.QueryRow(
			`SELECT COALESCE(role,'') FROM dm_user WHERE id = $1`, userID,
		).Scan(&cur)
		if err == sql.ErrNoRows {
			return false, "", "", "", nil
		}
		if err != nil {
			return false, "", "", "", err
		}
		if cur == "admin" {
			return false, "", "", "", ErrAdminTarget
		}
	}
	sets := "updated_at = NOW()"
	args := []interface{}{userID, adminID}
	n := 3
	if req.IsActive != nil {
		sets += fmt.Sprintf(", is_active = $%d", n)
		args = append(args, *req.IsActive)
		n++
	}
	if req.Role != "" {
		sets += fmt.Sprintf(", role = $%d", n)
		args = append(args, req.Role)
		n++
	}

	var name, email, cid string
	err := conn.DB.QueryRow(`
		UPDATE dm_user SET `+sets+`
		WHERE id = $1 AND id <> $2
		RETURNING first_name || ' ' || last_name, COALESCE(email,''), COALESCE(cid,'')`,
		args...,
	).Scan(&name, &email, &cid)
	if err == sql.ErrNoRows {
		return false, "", "", "", nil
	}
	return err == nil, name, email, cid, err
}
