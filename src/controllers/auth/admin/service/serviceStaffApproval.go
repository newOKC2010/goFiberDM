package adminService

import (
	utils "dm_backend/src/controllers/auth/admin/utils"
	conn "dm_backend/src/database"
)

type AdminInfo struct {
	Email string
	CID   *string
	Name  string
}

type StaffInfo struct {
	Email        string
	CID          *string
	FirstName    string
	LastName     string
	FacilityName string
	Role         string
}

// ดึง admin ที่ is_active=true ทั้งหมด (สำหรับส่ง alert)
func GetHospitalAdmins() ([]AdminInfo, error) {
	rows, err := conn.DB.Query(
		`SELECT email, cid, first_name || ' ' || last_name FROM dm_staff
		 WHERE role='admin' AND is_active=true`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []AdminInfo
	for rows.Next() {
		var a AdminInfo
		if err := rows.Scan(&a.Email, &a.CID, &a.Name); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, nil
}

// ดึงข้อมูล staff ตาม id (สำหรับส่ง alert หลังอนุมัติ)
func GetStaffByID(id int64) (*StaffInfo, error) {
	var s StaffInfo
	err := conn.DB.QueryRow(
		`SELECT email, cid, first_name, last_name, facility_name, role FROM dm_staff WHERE id=$1`, id,
	).Scan(&s.Email, &s.CID, &s.FirstName, &s.LastName, &s.FacilityName, &s.Role)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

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
