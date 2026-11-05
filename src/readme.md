# DM Backend — API Routes

Base URL: `http://localhost:8081`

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

### Routes (TODO)

| Method | Path | Role ที่เข้าได้ | คำอธิบาย |
|--------|------|----------------|----------|
| `POST` | `/record` | `patient`, `community` | บันทึกน้ำตาล/ความดัน |
| `GET` | `/record` | `patient` | ดูประวัติตัวเอง |
| `GET` | `/dashboard` | `hospital` | ดูภาพรวมทุกผู้ป่วย |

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
