package staffEditHandler

import (
	addUtils "dm_backend/src/controllers/record/patient/add/utils"
	patientEditHandler "dm_backend/src/controllers/record/patient/edit/handler"
)

// Validate — กฎเดียวกับ patient edit (ส่งเฉพาะ field ที่จะแก้)
func Validate(req addUtils.AddRequest) string {
	return patientEditHandler.Validate(req)
}
