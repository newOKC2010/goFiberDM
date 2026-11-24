# DM Backend — API

| Route | ทำอะไร | Auth |
|---|---|---|
| `POST /auth/register` | สมัครสมาชิก | — |
| `POST /auth/request-otp` | ขอ OTP ทาง email | — |
| `POST /auth/verify-otp` | ยืนยัน OTP → ได้ token | — |
| `GET /status` | เช็ค token | ทุก role |
| `POST /users-register` | staff ลงทะเบียนผู้ป่วย | staff, admin |
| `GET /record/patient` | ดูบันทึกตัวเอง (มี filter) | patient |
| `POST /record/patient` | บันทึกสุขภาพ | patient |
| `PATCH /record/patient/:id` | แก้ record ของตัวเอง | patient |

Route ที่ต้อง login ใส่ header: `Authorization: Bearer <token>`
error ทุก route: `{ "success": false, "message": "เหตุผล" }`

---

## POST /auth/register
```json
{
  "cid": "1234567890123",
  "first_name": "สมชาย",
  "last_name": "ใจดี",
  "gender": "ชาย",
  "birth_date": "15-01-1990",
  "phone": "0812345678",
  "email": "somchai@mail.com",
  "role": "patient"
}
```
- `gender`: ชาย | หญิง / `role`: patient(ใช้ได้เลย) | staff(รออนุมัติ)
- `email` ไม่บังคับ (ไม่ใส่ = login ไม่ได้) — `cid`/`email` ห้ามซ้ำ, `phone` 10 หลัก
- `cid` ซ้ำ+email ว่าง (staff ลงให้) → ต้อง `birth_date` ตรง + ใส่ `email` → ได้ `{"require_otp":true}` ส่ง OTP → ยิง form เดิมพร้อม `"otp":"xxxxxx"` เพื่อ claim

Response: `{ "success": true, "message": "ลงทะเบียนสำเร็จ" }`

## POST /auth/request-otp
```json
{ "email": "somchai@mail.com" }
```
Response: `{ "success": true, "message": "ส่งรหัส OTP ไปยัง email เรียบร้อย" }`

## POST /auth/verify-otp
```json
{ "email": "somchai@mail.com", "otp": "123456" }
```
Response: `{ "success": true, "message": "เข้าสู่ระบบสำเร็จ", "token": "eyJhbG...", "role": "patient" }`

## GET /status
Response: `{ "success": true, "user": { "id": 1, "email": "somchai@mail.com", "role": "patient" } }`

## POST /users-register
body เหมือน register แต่ไม่มี `role` (fix `patient`, ใช้งานได้ทันที, ไม่แจ้ง admin)

Response: `{ "success": true, "message": "เพิ่มข้อมูลผู้ป่วยสำเร็จ" }`

## GET /record/patient
Query (ใส่เท่าที่ต้องการ):
`?limit=20&offset=0&date_from=01-11-2026&date_to=30-11-2026&time_from=06:00&time_to=12:00&meal_timing=before_meal`
- `date_*`: DD-MM-YYYY / `time_*`: HH:MM / `meal_timing`: before_meal | after_meal
```json
{
  "success": true,
  "total": 1,
  "data": [{
    "id": 1, "recorded_at": "2026-11-24T13:00:00Z",
    "blood_sugar": 120, "meal_timing": "after_meal",
    "systolic": 120, "diastolic": 80, "pulse": 72,
    "note": null, "recorded_by": "สมชาย ใจดี"
  }]
}
```
- `meal_timing`: `before_meal` | `after_meal` / field ที่ไม่กรอกเป็น `null`
- ไม่พบข้อมูล → `404 { "success": false, "message": "ไม่พบข้อมูล" }`

## POST /record/patient
```json
{
  "blood_sugar": 120,
  "meal_timing": "after_meal",
  "systolic": 120,
  "diastolic": 80,
  "pulse": 72,
  "note": "หลังอาหารเย็น"
}
```
- ต้องมีอย่างน้อย 1 ค่า — ตัวเลขเต็ม 1-999 เท่านั้น
- `blood_sugar` ต้องคู่ `meal_timing` / `systolic` ต้องคู่ `diastolic` / `note` ไม่บังคับ

Response: `{ "success": true, "message": "บันทึกข้อมูลสำเร็จ" }`

## PATCH /record/patient/:id
ส่งเฉพาะ field ที่จะแก้ (อย่างน้อย 1 ตัว) — กฎตัวเลข 1-999 เหมือน add แต่ไม่บังคับใส่คู่
```json
{ "blood_sugar": 135 }
```
- แก้ได้เฉพาะ record ของตัวเอง — id ผิด/ไม่ใช่ของตัวเอง → `404`

Response: `{ "success": true, "message": "แก้ไขข้อมูลสำเร็จ" }`
