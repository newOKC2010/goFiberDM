package adminViewService

import (
	"fmt"
	"time"

	conn "dm_backend/src/database"
	utils "dm_backend/src/controllers/users/admin/view/utils"
)

// GetUsers — ผู้ใช้ตาม filter ยกเว้น admin ที่เรียก (excludeID)
func GetUsers(excludeID int64, f utils.Filter) ([]utils.UserRow, int, error) {
	where := "id <> $1 AND role IN ('patient','staff')"
	args := []interface{}{excludeID}
	n := 2
	add := func(cond string, v interface{}) {
		where += fmt.Sprintf(cond, n)
		args = append(args, v)
		n++
	}
	if f.Name != "" {
		where += fmt.Sprintf(" AND (first_name ILIKE $%d OR last_name ILIKE $%d)", n, n)
		args = append(args, "%"+f.Name+"%")
		n++
	}
	if f.Role != "" {
		add(" AND role = $%d", f.Role)
	}
	if f.IsActive != nil {
		add(" AND is_active = $%d", *f.IsActive)
	}

	var total int
	if err := conn.DB.QueryRow(
		`SELECT COUNT(*) FROM dm_user WHERE `+where, args...,
	).Scan(&total); err != nil {
		return nil, 0, err
	}

	args = append(args, f.Limit, f.Offset)
	rows, err := conn.DB.Query(`
		SELECT id, cid, first_name || ' ' || last_name,
		       COALESCE(email,''), COALESCE(role,''), is_active, created_at
		FROM dm_user
		WHERE `+where+fmt.Sprintf(`
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d`, n, n+1), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []utils.UserRow
	for rows.Next() {
		var u utils.UserRow
		var created time.Time
		if err := rows.Scan(&u.ID, &u.CID, &u.Name, &u.Email, &u.Role, &u.IsActive, &created); err != nil {
			return nil, 0, err
		}
		u.CreatedAt = created.Format(time.RFC3339)
		list = append(list, u)
	}
	if list == nil {
		list = []utils.UserRow{}
	}
	return list, total, nil
}
