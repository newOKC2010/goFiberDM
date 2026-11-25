package staffAddHandler

import (
	regHandler "dm_backend/src/controllers/auth/register/handler"
	patientAddHandler "dm_backend/src/controllers/record/patient/add/handler"
	utils "dm_backend/src/controllers/record/staffAdmin/add/utils"
)

// Validate — cid ถูกรูปแบบ + กฎค่าสุขภาพเดียวกับ patient add
func Validate(req utils.AddRequest) string {
	if msg := regHandler.ValidateCID(req.CID); msg != "" {
		return msg
	}
	return patientAddHandler.Validate(req.AddRequest)
}
