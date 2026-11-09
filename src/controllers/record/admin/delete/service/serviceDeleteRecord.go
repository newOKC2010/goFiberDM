package adminDeleteService

import conn "dm_backend/src/database"

func SoftDeleteRecord(recordID, staffID int64) (bool, error) {
	res, err := conn.DB.Exec(
		`UPDATE dm_record
		 SET deleted_at = NOW(), deleted_by = $1
		 WHERE id = $2 AND deleted_at IS NULL`,
		staffID, recordID,
	)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}
