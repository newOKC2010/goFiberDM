# DM Backend — API Routes

Base URL: `http://localhost:8081`

---

## Register

### POST `/register/patient`
ลงทะเบียนผู้ป่วยใหม่ (ไม่ต้อง token)

**Request**
```json
{
  "first_name": "สมชาย",
  "last_name":  "ใจดี",
  "gender":     "ชาย",
  "email":      "patient@example.com",
  "cid":        "1234567890123",
  "birth_date": "1990-01-15",
  "age":        35,
  "phone":      "0812345678"
}
```
> `cid`, `birth_date`, `age`, `phone` — optional

**Response**
```json
{ "success": true, "message": "ลงทะเบียนสำเร็จ" }
```
**Error cases:** `400` ข้อมูลไม่ครบ/ไม่ถูกต้อง · `409` email/CID ซ้ำ · `500`

---

### POST `/register/staff`
ลงทะเบียนเจ้าหน้าที่ (`is_active = false` รอ admin อนุมัติ) — หลัง register สำเร็จ จะส่ง alert แจ้ง hospital admin ทุกคนทั้ง email และ LINE หมอพร้อม (ถ้ามี CID)

**Request**
```json
{
  "first_name":    "สมศรี",
  "last_name":     "รักดี",
  "facility_code": "11301",
  "facility_name": "โรงพยาบาลบางเลน",
  "email":         "staff@example.com",
  "cid":           "1234567890123"
}
```
> `cid` — optional · `facility_code = 11301` → role = `hospital`, อื่นๆ → `community`

**Response**
```json
{ "success": true, "message": "ลงทะเบียนสำเร็จ รอการอนุมัติจากผู้ดูแลระบบ", "role": "hospital" }
```
**Error cases:** `400` ข้อมูลไม่ครบ · `409` email/CID ซ้ำ · `500`

---

## Auth — ทุก role ใช้ route เดียวกัน

ระบบค้นหา email ใน `dm_patient` ก่อน ถ้าไม่เจอค้นใน `dm_staff` อัตโนมัติ

### POST `/auth/request-otp`
ขอ OTP → ส่งไปทั้ง **email** และ **LINE หมอพร้อม** (ถ้ามี CID)

**Request**
```json
{ "email": "user@example.com" }
```
**Response**
```json
{ "success": true, "message": "ส่งรหัส OTP ไปยัง email เรียบร้อย" }
```
**Error cases:** `400` ไม่ระบุ email · `403` บัญชีถูกระงับ/รออนุมัติ · `404` ไม่พบบัญชี · `500`

---

### POST `/auth/verify-otp`
ยืนยัน OTP → รับ JWT token + role

**Request**
```json
{ "email": "user@example.com", "otp": "123456" }
```
**Response**
```json
{
  "success": true,
  "message": "เข้าสู่ระบบสำเร็จ",
  "token": "eyJ...",
  "role": "patient"
}
```
> `role` จะเป็น `patient` / `community` / `hospital`

**Error cases:** `400` · `401` OTP ไม่ถูกต้อง/หมดอายุ · `403` · `404`

---

## Protected Routes

ทุก route ต้องส่ง header:
```
Authorization: Bearer <token>
```

### GET `/status`
ตรวจสอบสถานะ token (ทุก role เข้าได้)

**Response**
```json
{
  "success": true,
  "user": { "id": 1, "email": "user@example.com", "role": "patient" }
}
```
**Error cases:** `401` token ไม่ถูกต้อง/หมดอายุ · `403` บัญชีถูกระงับ

---

## Record

### POST `/record/patient`
บันทึกข้อมูลน้ำตาล/ความดันตัวเอง — `patient` เท่านั้น

**Header:** `Authorization: Bearer <patient_token>`

**Request**
```json
{
  "blood_sugar": 120.5,
  "meal_timing": "after_meal",
  "systolic":    130,
  "diastolic":   85,
  "pulse":       72,
  "note":        "หลังอาหารเย็น",
  "recorded_at": "2026-11-09T18:00:00"
}
```
> ต้องมีอย่างน้อย `blood_sugar` หรือ `systolic`+`diastolic`
> `meal_timing` ต้องเป็น `before_meal` หรือ `after_meal`
> `pulse`, `note`, `recorded_at` — optional (ถ้าไม่ส่ง `recorded_at` ใช้เวลาปัจจุบัน)

**Response**
```json
{ "success": true, "message": "บันทึกสำเร็จ", "id": 1 }
```
**Error cases:** `400` ข้อมูลไม่ครบ/ไม่ถูกต้อง · `401` · `500`

---

### PATCH `/record/patient/:id`
แก้ไขข้อมูลที่เคยบันทึก — `patient` เท่านั้น (แก้ไขได้เฉพาะของตัวเอง)

**Header:** `Authorization: Bearer <patient_token>`

**Request** (ส่งเฉพาะ field ที่ต้องการแก้ไข)
```json
{
  "blood_sugar": 115.0,
  "meal_timing": "before_meal",
  "systolic":    125,
  "diastolic":   80,
  "pulse":       70,
  "note":        "แก้ไขบันทึก",
  "recorded_at": "2026-11-09T18:30:00"
}
```
> ต้องส่งอย่างน้อย 1 field

**Response**
```json
{ "success": true, "message": "แก้ไขสำเร็จ" }
```
**Error cases:** `400` ไม่มีข้อมูล/ไม่ถูกต้อง · `403` ไม่มีสิทธิ์ (record ไม่ใช่ของตัวเอง) · `404` ไม่พบ record · `500`

---

### GET `/record/patient`
ดูประวัติการบันทึกน้ำตาล/ความดันของตัวเอง — `patient` เท่านั้น

**Header:** `Authorization: Bearer <patient_token>`

**Query Params**
| param | default | คำอธิบาย |
|-------|---------|----------|
| `page` | 1 | หน้าที่ต้องการ |
| `limit` | 10 | จำนวนต่อหน้า |

**Response**
```json
{
  "success": true,
  "message": "ดึงข้อมูลสำเร็จ",
  "data": [
    {
      "id": 1,
      "recorded_at": "2026-11-09T10:00:00+07:00",
      "blood_sugar": 120.5,
      "meal_timing": "after_meal",
      "systolic": 130,
      "diastolic": 85,
      "pulse": 72,
      "recorder_type": "self",
      "note": ""
    }
  ],
  "total": 5
}
```
> `blood_sugar`, `meal_timing`, `systolic`, `diastolic`, `pulse`, `note` — อาจเป็น null ถ้าไม่ได้บันทึก

**Error cases:** `401` · `403`

---

## Record — Community

### POST `/record/community`
บันทึกข้อมูลน้ำตาล/ความดันให้ผู้ป่วย — `community` เท่านั้น

**Header:** `Authorization: Bearer <community_token>`

**Request**
```json
{
  "patient_id":  2,
  "blood_sugar": 120.5,
  "meal_timing": "after_meal",
  "systolic":    130,
  "diastolic":   85,
  "pulse":       72,
  "note":        "",
  "recorded_at": "2026-11-09T18:00:00"
}
```
> `patient_id` — required · ต้องมี blood_sugar หรือ systolic+diastolic อย่างน้อยหนึ่งอย่าง

**Response:** `{ "success": true, "message": "บันทึกสำเร็จ", "id": 1 }`
**Error cases:** `400` · `404` ไม่พบผู้ป่วย · `500`

---

### GET `/record/community`
ดูรายการที่ตัวเองบันทึก — `community` เท่านั้น

**Query Params:** `page` (default 1), `limit` (default 10)

**Response**
```json
{
  "success": true, "message": "ดึงข้อมูลสำเร็จ",
  "data": [{ "id": 1, "patient_id": 2, "patient_name": "สมชาย ใจดี", "recorded_at": "...", "..." : "..." }],
  "total": 5
}
```

---

### PATCH `/record/community/:id`
แก้ไขข้อมูลที่ตัวเองบันทึก — `community` เท่านั้น

**Request:** ส่งเฉพาะ field ที่แก้ไข (เหมือน PATCH patient)
**Response:** `{ "success": true, "message": "แก้ไขสำเร็จ" }`
**Error cases:** `400` · `403` ไม่มีสิทธิ์ · `404` · `500`

---

## Admin (role=`admin` เท่านั้น)

### GET `/admin/staff/pending`
รายชื่อเจ้าหน้าที่ที่รออนุมัติ (`is_active = false`) แบบ pagination

**Header:** `Authorization: Bearer <admin_token>`

**Query Params**
| param | default | คำอธิบาย |
|-------|---------|----------|
| `page` | 1 | หน้าที่ต้องการ |
| `limit` | 10 | จำนวนต่อหน้า |
| `search` | - | ค้นหาจากชื่อ / email / สถานพยาบาล |

**Response**
```json
{
  "success": true,
  "message": "ดึงข้อมูลสำเร็จ",
  "data": [ { "id": 1, "first_name": "สมศรี", "role": "hospital", "..." : "..." } ],
  "total": 25
}
```

---

### PATCH `/admin/staff/:id/status`
อนุมัติ/ปฏิเสธบัญชีเจ้าหน้าที่ — ถ้าอนุมัติ (`is_active: true`) จะส่ง alert แจ้งเตือนไปยัง staff ทั้ง email และ LINE หมอพร้อม (ถ้ามี CID)

**Header:** `Authorization: Bearer <admin_token>`

**Request**
```json
{ "is_active": true }
```
**Response**
```json
{ "success": true, "message": "อนุมัติบัญชีเรียบร้อย" }
```
**Error cases:** `400` id ไม่ถูกต้อง · `404` ไม่พบเจ้าหน้าที่ · `500`

---

## JWT Claims

```json
{ "id": 1, "email": "user@example.com", "role": "patient" }
```

| role | กลุ่ม | สิทธิ์ |
|------|-------|--------|
| `patient` | ผู้ป่วย | เพิ่ม/แก้ไขข้อมูลตัวเอง · ดูได้แค่ข้อมูลตัวเอง |
| `community` | เจ้าหน้าที่ชุมชน | เพิ่ม/แก้ไขข้อมูลตัวเอง · เพิ่มข้อมูล patient ได้ · ดูได้แค่ข้อมูลตัวเองและที่ตัวเองลงไว้ |
| `hospital` | เจ้าหน้าที่ รพ. | ทุกอย่างของ community + dashboard ภาพรวม + ลบข้อมูลได้ทุกคน (soft delete) |
| `admin` | ผู้ดูแลระบบ | ทุกอย่างของทุก role + ปลด/เปิด active + รับ alert เมื่อมีเจ้าหน้าที่ลงทะเบียน (ตั้งค่าใน DB เท่านั้น) |

---

## Tables

| ตาราง | ใช้เก็บ |
|-------|---------|
| `dm_patient` | ข้อมูลผู้ป่วย (email UNIQUE, otp) |
| `dm_patient_token` | JWT token ผู้ป่วย |
| `dm_staff` | เจ้าหน้าที่ community/hospital (email UNIQUE, otp) |
| `dm_staff_token` | JWT token เจ้าหน้าที่ |
| `dm_record` | บันทึกน้ำตาล/ความดัน (ยังไม่เปิดใช้) |

---

## Changelog

| วันที่ | รายการเปลี่ยนแปลง |
|--------|------------------|
| 2026-11-05 | เปลี่ยน login จาก CID → email สำหรับทั้ง patient และ staff |
| 2026-11-05 | เพิ่มการส่ง OTP ทั้ง email + LINE MOPH (ถ้ามี CID) |
| 2026-11-05 | JWT claims เปลี่ยนจาก `cid` → `email` |
| 2026-11-05 | เพิ่ม `GET /status` ตรวจสอบ token (ทุก role) |
| 2026-11-05 | เพิ่ม `POST /register/patient` · ตัด `hn` เพิ่ม `phone`, `age` |
| 2026-11-05 | เพิ่ม `POST /register/staff` · `dm_staff.is_active` default = `false` |
| 2026-11-05 | เพิ่ม `GET /admin/staff/pending` + `PATCH /admin/staff/:id/status` |
| 2026-11-09 | รวม auth เป็น route เดียว: `/auth/request-otp`, `/auth/verify-otp` (ค้นหา email อัตโนมัติ) |
| 2026-11-09 | `POST /register/staff` — ส่ง alert แจ้ง hospital admin ทุกคนหลัง register |
| 2026-11-09 | `PATCH /admin/staff/:id/status` — ส่ง alert แจ้ง staff หลังได้รับอนุมัติ |
| 2026-11-09 | เพิ่ม role `admin` แยกจาก `hospital` — admin เท่านั้นที่รับ alert และอนุมัติ staff |
| 2026-11-09 | เพิ่ม `GET /record/patient` — ดูประวัติน้ำตาล/ความดันตัวเอง (patient) แบบ pagination |
| 2026-11-09 | เพิ่ม `POST /record/patient` — บันทึกข้อมูลน้ำตาล/ความดันตัวเอง (patient) |
| 2026-11-09 | เพิ่ม `GET/POST/PATCH /record/community` — community บันทึก/ดู/แก้ไขข้อมูลผู้ป่วย |
| 2026-11-09 | `dm_patient.cid` เปลี่ยนเป็น NOT NULL (บังคับกรอก CID ตอน register) |
| 2026-11-09 | `dm_record` เปลี่ยน `patient_id FK` → `patient_cid VARCHAR(13)` |
| 2026-11-09 | community/hospital/admin บันทึกของตัวเอง (ไม่ส่ง cid) หรือให้คนอื่น (ส่ง cid) พร้อม CID validation |
| 2026-11-09 | เพิ่ม `PATCH /record/patient/:id` — แก้ไขข้อมูล (patient, เฉพาะของตัวเอง) |
