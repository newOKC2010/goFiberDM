package staffAddUtils

import addUtils "dm_backend/src/controllers/record/patient/add/utils"

// AddRequest — staff/admin บันทึกข้อมูลให้ผู้ป่วย (หา user จาก cid)
type AddRequest struct {
	addUtils.AddRequest
	CID string `json:"cid"` // required: 13 หลัก
}

type Response struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}
