export const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL

export const API_ENDPOINTS = {
  AUTH: {
    REGISTER:    '/auth/register',
    REQUEST_OTP: '/auth/request-otp',
    VERIFY_OTP:  '/auth/verify-otp',
    STATUS:      '/status',
  },
  USERS: {
    LIST:     '/users',
    UPDATE:   '/users',           // PATCH /users/:id
    REGISTER: '/users-register',  // staff/admin ลงทะเบียนผู้ป่วย
  },
  RECORD: {
    PATIENT_VIEW:   '/record/patient/myself',
    PATIENT_ADD:    '/record/patient/myself',
    PATIENT_EDIT:   '/record/patient/myself', // PATCH /record/patient/myself/:id
    STAFF_VIEW:     '/record/staff',
    STAFF_MINE:     '/record/staff/mine',
    STAFF_ADD:      '/record/staff',
    STAFF_EDIT:     '/record/staff',          // PATCH /record/staff/:id
    STAFF_PATIENTS: '/record/staff/patients', // รายชื่อผู้ป่วยสำหรับ dropdown ฟอร์มบันทึก
  },
  DASHBOARD: {
    VIEW:     '/dashboard',           // การ์ดสรุป + ค่าเกินเกณฑ์ล่าสุด
    PATIENTS: '/dashboard/patients',  // รายชื่อผู้ป่วยสำหรับ dropdown
    TREND:    '/dashboard/trend',     // แนวโน้มรายบุคคล ?cid=&date_from=&date_to=
  },
}
