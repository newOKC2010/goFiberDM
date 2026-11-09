package adminService

import (
	conn "dm_backend/src/database/connection"
	utils "dm_backend/src/controllers/auth/admin/utils"
)

func GetPendingStaff(page, limit int, search string) ([]utils.StaffPending, int, error) {
	searchParam := "%" + search + "%"

	var total int
	err := conn.DB.QueryRow(
		`SELECT COUNT(*) FROM dm_staff
		 WHERE is_active = false
		 AND (first_name ILIKE $1 OR last_name ILIKE $1 OR email ILIKE $1 OR facility_name ILIKE $1)`,
		searchParam,
	).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	rows, err := conn.DB.Query(
		`SELECT id, cid, first_name, last_name, role, facility_code, facility_name, email, is_active, created_at::text
		 FROM dm_staff
		 WHERE is_active = false
		 AND (first_name ILIKE $1 OR last_name ILIKE $1 OR email ILIKE $1 OR facility_name ILIKE $1)
		 ORDER BY created_at ASC
		 LIMIT $2 OFFSET $3`,
		searchParam, limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []utils.StaffPending
	for rows.Next() {
		var s utils.StaffPending
		if err := rows.Scan(
			&s.ID, &s.CID, &s.FirstName, &s.LastName,
			&s.Role, &s.FacilityCode, &s.FacilityName,
			&s.Email, &s.IsActive, &s.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		list = append(list, s)
	}
	return list, total, nil
}

func UpdateStaffStatus(id int64, isActive bool) (bool, error) {
	result, err := conn.DB.Exec(
		`UPDATE dm_staff SET is_active=$1, updated_at=NOW() WHERE id=$2`,
		isActive, id,
	)
	if err != nil {
		return false, err
	}
	rows, _ := result.RowsAffected()
	return rows > 0, nil
}
