package adminHandler

import (
	utils "dm_backend/src/controllers/auth/admin/utils"
)

func SetDefaultPagination(query *utils.GetPendingQuery) {
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.Limit <= 0 {
		query.Limit = 10
	}
}
