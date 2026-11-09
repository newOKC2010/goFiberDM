package patientViewHandler

import utils "dm_backend/src/controllers/record/patient/view/utils"

func SetDefaultPagination(q *utils.GetRecordQuery) {
	if q.Page <= 0 {
		q.Page = 1
	}
	if q.Limit <= 0 {
		q.Limit = 10
	}
}
