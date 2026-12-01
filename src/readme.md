# DM Backend — API

| Route | ทำอะไร | Auth |
|---|---|---|
| `POST /auth/register` | สมัครสมาชิก | — |
| `POST /auth/request-otp` | ขอ OTP ทาง email | — |
| `POST /auth/verify-otp` | ยืนยัน OTP → ได้ token | — |
| `GET /status` | เช็ค token | ทุก role |
| `POST /users-register` | staff ลงทะเบียนผู้ป่วย | staff, admin |
| `GET /users` | ดูรายชื่อผู้ใช้ทั้งหมด (ไม่รวมตัวเอง) | admin |
| `PATCH /users/:id` | เปิด/ระงับใช้งานผู้ใช้ | admin |
| `GET /dashboard` | การ์ดสรุป + ค่าผิดปกติล่าสุด + แนวโน้มรายวัน | admin |
| `GET /record/patient/myself` | ดูบันทึกของตัวเองทั้งหมด (มี filter) | patient |
| `POST /record/patient/myself` | บันทึกสุขภาพ | patient |
| `PATCH /record/patient/myself/:id` | แก้ record ของตัวเอง | patient |
| `POST /record/staff` | staff บันทึกให้ผู้ป่วย | staff, admin |
| `GET /record/staff` | ดู record ทั้งหมดทุก role (filter ได้) | staff, admin |
| `GET /record/staff/mine` | ดูเฉพาะที่ตัวเองกรอกให้คนอื่น | staff, admin |
| `PATCH /record/staff/:id` | แก้เฉพาะที่ตัวเองกรอกให้คนอื่น | staff, admin |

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
body เหมือน register แต่ไม่มี `role` (fix `patient`, ใช้งานได้ทันที, ไม่แจ้ง admin) และไม่มี `email`

Response: `{ "success": true, "message": "เพิ่มข้อมูลผู้ป่วยสำเร็จ" }`

## GET /users  (admin — ต้อง login)
แสดงเฉพาะ role `patient`/`staff` (admin ไม่โผล่) — เรียงใหม่สุดก่อน

Query params (optional): `name` (ค้นบางส่วน), `role` (patient/staff),
`status` (true/false), `limit` (default 20, max 100), `offset`

Response:
```json
{
  "success": true,
  "total": 2,
  "data": [
    {
      "id": 3, "cid": "1234567890123",
      "name": "สมชาย ใจดี",
      "email": "somchai@mail.com",
      "role": "patient", "is_active": true,
      "created_at": "2026-11-25T13:00:00Z"
    }
  ]
}
```

## PATCH /users/:id  (admin — ต้อง login)
เปลี่ยนสถานะ/role ผู้ใช้ — `id` เอาจาก `GET /users` (แก้ตัวเองไม่ได้)

Body (ส่งอย่างน้อย 1 อย่าง):
```json
{ "is_active": true }
{ "role": "staff" }
{ "is_active": true, "role": "patient" }
```

- `is_active`: true = เปิดใช้งาน / false = ระงับ → แจ้งผู้ใช้ทาง email + LINE ทั้งสองกรณี
- `role`: เปลี่ยนได้เฉพาะ `"patient"` หรือ `"staff"` (ตั้งเป็น admin ไม่ได้)
  และเปลี่ยน role ของผู้ใช้ที่เป็น admin อยู่แล้วไม่ได้ → `403` → ไม่แจ้ง

Response: `{ "success": true, "message": "เปิดใช้งาน และเปลี่ยน role เป็น staff สมชาย ใจดี แล้ว" }`

## GET /dashboard  (admin — ต้อง login)
Query params (optional): `date_from`/`date_to` (DD-MM-YYYY, ช่วงของ `trend` — default 7 วันล่าสุด, สูงสุด 366 วัน),
`limit` (จำนวน `abnormal` — default 10, max 50)

"ผิดปกติ" ใช้เกณฑ์เดียวกับ threshold alert (`THRESHOLD_*` ใน `.env`)

Response:
```json
{
  "success": true,
  "summary": {
    "patient_active": 3, "patient_inactive": 0,
    "staff_active": 2, "staff_pending": 1,
    "record_today": 11, "record_month": 16,
    "abnormal_patient_today": 3
  },
  "abnormal": [
    {
      "id": 16, "recorded_at": "2026-11-25T14:39:40+07:00",
      "blood_sugar": 162, "meal_timing": "after_meal",
      "systolic": 130, "diastolic": 80, "pulse": 80, "note": null,
      "recorded_by": "admin admin",
      "patient_name": "สมชาย ใจดี", "patient_cid": "1234567890123"
    }
  ],
  "trend": [
    {
      "date": "2026-11-25", "record_count": 11,
      "avg_sugar_before": null, "avg_sugar_after": 158.4,
      "avg_systolic": 137.3, "avg_diastolic": 86.9,
      "abnormal_count": 9
    }
  ]
}
```
- `staff_pending` = staff ที่ `is_active=false` (รวมทั้งรออนุมัติและถูกระงับ)
- `trend` ส่งครบทุกวันในช่วง — วันที่ไม่มี record: `record_count` = 0, ค่าเฉลี่ย = `null`

## GET /record/patient/myself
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
- เห็นทั้งที่ตัวเองกรอกและ staff กรอกให้ (`recorded_by` บอกว่าใครกรอก)
- ไม่พบข้อมูล → `404 { "success": false, "message": "ไม่พบข้อมูล" }`

## POST /record/patient/myself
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

## PATCH /record/patient/myself/:id
ส่งเฉพาะ field ที่จะแก้ (อย่างน้อย 1 ตัว) — กฎตัวเลข 1-999 เหมือน add แต่ไม่บังคับใส่คู่
```json
{ "blood_sugar": 135 }
```
- แก้ได้เฉพาะ record ของตัวเอง — id ผิด/ไม่ใช่ของตัวเอง → `404`

Response: `{ "success": true, "message": "แก้ไขข้อมูลสำเร็จ" }`

## POST /record/staff
body เหมือน `/record/patient/myself` + เพิ่ม `cid` ของผู้ป่วย:
```json
{
  "cid": "1234567890123",
  "blood_sugar": 160,
  "meal_timing": "after_meal"
}
```
- `cid` ต้องมีในระบบ + เป็น `patient` + `is_active=true` ไม่งั้น `403`
- `recorded_by` = staff ที่กรอก / ค่าเกินเกณฑ์แจ้ง admin เหมือนกัน

Response: `{ "success": true, "message": "บันทึกข้อมูลสำเร็จ" }`

## GET /record/staff และ GET /record/staff/mine
- `/record/staff` — record ทั้งหมดทุก user ไม่จำกัด role
- `/record/staff/mine` — เฉพาะ record ที่ตัวเองกรอกให้คนอื่น (`recorded_by=me AND user_id!=me`)
- filter เหมือนกันทั้งคู่: `?cid&name&date_from&date_to&time_from&time_to&meal_timing&limit&offset`
- `cid` ตรงเป๊ะ 13 หลัก / `name` ค้นบางส่วนชื่อ-นามสกุล
- response เหมือน patient view + `patient_name`, `patient_cid` — ไม่พบข้อมูล → `404`

## PATCH /record/staff/:id
`:id` = `id` ของ record (ดูจาก `GET /record/staff/mine`) — **ไม่ต้องส่ง cid**

Body — ส่งเฉพาะ field ที่จะแก้:
```json
{
  "blood_sugar": 162,
  "note": "แก้ไขค่าน้ำตาล"
}
```
- แก้ได้เฉพาะ record ที่ `recorded_by = ตัวเอง` และ `user_id ≠ ตัวเอง`
- ไม่ใช่ของตัวเอง/ไม่พบ → `404` / ค่าเกินเกณฑ์แจ้ง admin เหมือนกัน

Response: `{ "success": true, "message": "แก้ไขข้อมูลสำเร็จ" }`
