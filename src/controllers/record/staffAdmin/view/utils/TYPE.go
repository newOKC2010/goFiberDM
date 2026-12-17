package staffViewUtils

import patientViewUtils "dm_backend/src/controllers/record/patient/view/utils"

// Response — รูปแบบเดียวกับ patient view
type Response = patientViewUtils.Response

// PatientOption — ตัวเลือกผู้ป่วยใน dropdown ของฟอร์มบันทึก
type PatientOption struct {
	CID  string `json:"cid"`
	Name string `json:"name"`
}

// PatientsResponse — GET /record/staff/patients
type PatientsResponse struct {
	Success  bool            `json:"success"`
	Message  string          `json:"message,omitempty"`
	Patients []PatientOption `json:"patients"`
}
