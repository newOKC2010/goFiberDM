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
ลงทะเบียนเจ้าหน้าที่ (`is_active = false` รอ admin อนุมัติ)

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

## Admin (hospital เท่านั้น)

### GET `/admin/staff/pending`
รายชื่อเจ้าหน้าที่ที่รออนุมัติ (`is_active = false`) แบบ pagination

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
  "data": [ { "id": 1, "first_name": "สมศรี", "role": "hospital", "..." : "..." } ],
  "total": 25
}
```

---

### PATCH `/admin/staff/:id/status`
อนุมัติ/ปฏิเสธบัญชีเจ้าหน้าที่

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

## JWT Claims

```json
{ "id": 1, "email": "user@example.com", "role": "patient" }
```

| role | กลุ่ม | สิทธิ์ |
|------|-------|--------|
| `patient` | ผู้ป่วย | บันทึก/ดูข้อมูลตัวเอง |
| `community` | เจ้าหน้าที่ชุมชน | บันทึกแทนผู้ป่วย |
| `hospital` | เจ้าหน้าที่ รพ. | ดู dashboard ภาพรวม / admin |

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
