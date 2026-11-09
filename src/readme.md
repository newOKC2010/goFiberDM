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
> `cid`, `birth_date`, `phone` — optional

**Response**
```json
{ "success": true, "message": "ลงทะเบียนสำเร็จ" }
```
**Error cases:** `400` ข้อมูลไม่ครบ · `409` email ซ้ำ · `500` ระบบขัดข้อง

---

### POST `/register/staff`
ลงทะเบียนเจ้าหน้าที่ (is_active = false รอ admin อนุมัติ)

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

## Admin (hospital เท่านั้น)

### GET `/admin/staff/pending`
ดูรายชื่อเจ้าหน้าที่ที่รออนุมัติ (`is_active = false`) แบบ pagination

**Header:** `Authorization: Bearer <hospital_token>`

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
  "data": [ { "id": 1, "first_name": "สมศรี", "role": "hospital", ... } ],
  "total": 25
}
```

---

### PATCH `/admin/staff/:id/status`
อนุมัติ หรือ ปฏิเสธบัญชีเจ้าหน้าที่

**Header:** `Authorization: Bearer <hospital_token>`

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

## Auth — ผู้ป่วย

### POST `/auth/patient/request-otp`
ขอ OTP ผู้ป่วย → ส่งไปทั้ง **email** และ **LINE หมอพร้อม** (ถ้ามี CID)

**Request**
```json
{ "email": "patient@example.com" }
```
**Response**
```json
{ "success": true, "message": "ส่งรหัส OTP ไปยัง email และ LINE หมอพร้อมเรียบร้อย" }
```
**Error cases:** `400` ไม่ระบุ email · `403` บัญชีถูกระงับ · `404` ไม่พบผู้ป่วย · `500` ระบบขัดข้อง

---

### POST `/auth/patient/verify-otp`
ยืนยัน OTP → รับ JWT token

**Request**
```json
{ "email": "patient@example.com", "otp": "123456" }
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
**Error cases:** `400` · `401` OTP ไม่ถูกต้อง/หมดอายุ · `403` · `404`

---

## Auth — เจ้าหน้าที่

### POST `/auth/staff/request-otp`
ขอ OTP เจ้าหน้าที่ → ส่งไปทั้ง **email** และ **LINE หมอพร้อม** (ถ้ามี CID)

**Request**
```json
{ "email": "staff@example.com" }
```
**Response**
```json
{ "success": true, "message": "ส่งรหัส OTP ไปยัง email และ LINE หมอพร้อมเรียบร้อย" }
```
**Error cases:** `400` · `403` · `404` · `500`

---

### POST `/auth/staff/verify-otp`
ยืนยัน OTP → รับ JWT token พร้อม role

**Request**
```json
{ "email": "staff@example.com", "otp": "123456" }
```
**Response**
```json
{
  "success": true,
  "message": "เข้าสู่ระบบสำเร็จ",
  "token": "eyJ...",
  "role": "community"
}
```
> `role` จะเป็น `community` หรือ `hospital`

**Error cases:** `400` · `401` · `403` · `404`

---

## Protected Routes

ทุก route ต้องส่ง header:
```
Authorization: Bearer <token>
```

### GET `/status`
ตรวจสอบสถานะ token และดูข้อมูลตัวเอง (ทุก role เข้าได้)

**Response**
```json
{
  "success": true,
  "user": {
    "id": 1,
    "email": "user@example.com",
    "role": "patient"
  }
}
```
**Error cases:** `401` token ไม่ถูกต้อง/หมดอายุ · `403` บัญชีถูกระงับ

---

### POST `/record`
บันทึกน้ำตาล/ความดัน — `patient` บันทึกตัวเอง / `community` บันทึกแทนผู้ป่วย

**Request**
```json
{
  "patient_id":  2,
  "blood_sugar": 120.5,
  "meal_timing": "after_meal",
  "systolic":    130,
  "diastolic":   85,
  "pulse":       72,
  "note":        ""
}
```
> `patient` ไม่ต้องส่ง `patient_id` (ใช้จาก token) · `community` ต้องระบุ `patient_id`
> ต้องมีอย่างน้อย `blood_sugar` หรือ `systolic`

**Response**
```json
{ "success": true, "message": "บันทึกสำเร็จ", "id": 1 }
```

---

### GET `/record`
ดูประวัติการบันทึกของตัวเอง — `patient` เท่านั้น

**Response**
```json
{
  "success": true,
  "total": 3,
  "data": [
    {
      "id": 1,
      "patient_id": 1,
      "blood_sugar": 120.5,
      "meal_timing": "after_meal",
      "systolic": 130,
      "diastolic": 85,
      "pulse": 72,
      "recorder_type": "self",
      "staff_id": null,
      "note": "",
      "recorded_at": "2026-11-05T10:00:00Z"
    }
  ]
}
```

---

### GET `/dashboard` _(TODO)_

---

## JWT Claims

```json
{ "id": 1, "email": "user@example.com", "role": "patient" }
```

| role | กลุ่ม | สิทธิ์ |
|------|-------|--------|
| `patient` | ผู้ป่วย | บันทึก/ดูข้อมูลตัวเอง |
| `community` | เจ้าหน้าที่ชุมชน | บันทึกแทนผู้ป่วย |
| `hospital` | เจ้าหน้าที่ รพ. | ดู dashboard ภาพรวม |

---

## Tables

| ตาราง | ใช้เก็บ |
|-------|---------|
| `dm_patient` | ข้อมูลผู้ป่วย (cid, email UNIQUE, otp) |
| `dm_patient_token` | JWT token ผู้ป่วย |
| `dm_staff` | เจ้าหน้าที่ community/hospital (cid, email UNIQUE, otp) |
| `dm_staff_token` | JWT token เจ้าหน้าที่ |
| `dm_record` | บันทึกน้ำตาล/ความดัน |

---

## Changelog

| วันที่ | รายการเปลี่ยนแปลง |
|--------|------------------|
| 2026-11-05 | เปลี่ยน login จาก CID → email สำหรับทั้ง patient และ staff |
| 2026-11-05 | เพิ่มการส่ง OTP ทั้ง email + LINE MOPH (ถ้ามี CID) |
| 2026-11-05 | JWT claims เปลี่ยนจาก `cid` → `email` |
| 2026-11-05 | เพิ่ม `GET /status` ตรวจสอบ token (ทุก role) |
| 2026-11-05 | เพิ่ม `POST /register/patient` ลงทะเบียนผู้ป่วย |
| 2026-11-05 | `dm_patient` ตัด `hn` ออก เพิ่ม `phone` |
| 2026-11-05 | `dm_patient` เพิ่ม `age SMALLINT` |
| 2026-11-05 | เพิ่ม `POST /register/staff` · `dm_staff.is_active` default = `false` |
