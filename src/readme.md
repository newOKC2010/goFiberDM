# DM Backend — API Routes

Base URL: `http://localhost:8081`

---

## Register

### POST `/register/patient`
ลงทะเบียนผู้ป่วยใหม่ (ไม่ต้อง token)

**Request**
```json
{
  "cid":        "1234567890123",
  "first_name": "สมชาย",
  "last_name":  "ใจดี",
  "gender":     "ชาย",
  "birth_date": "1990-01-15",
  "age":        35,
  "phone":      "0812345678",
  "email":      "patient@example.com"
}
```
> ทุก field **required** · `gender` ต้องเป็น `ชาย` หรือ `หญิง`

**Logic ตรวจ CID**

| กรณี | ผล |
|------|----|
| CID ซ้ำใน `dm_staff` (is_active=true) | ❌ 409 |
| CID ซ้ำใน `dm_patient` และมี email แล้ว | ❌ 409 |
| CID ซ้ำใน `dm_patient` แต่ email = NULL (staff เคยลงให้) | ✅ **UPDATE** ข้อมูลทั้งหมด |
| CID ไม่มีในระบบ | ✅ **INSERT** ใหม่ |

**Response**
```json
{ "success": true, "message": "ลงทะเบียนสำเร็จ" }
```
**Error cases:** `400` ข้อมูลไม่ครบ/ไม่ถูกต้อง · `409` email/CID ซ้ำ · `500`

---

### POST `/register/staff`
ลงทะเบียนเจ้าหน้าที่ (`is_active = false` รอ admin อนุมัติ)
หลัง register สำเร็จ จะส่ง alert แจ้ง hospital admin ทุกคนทั้ง email และ LINE หมอพร้อม (ถ้ามี CID)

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

**Logic ตรวจ CID**

| กรณี | ผล |
|------|----|
| CID ซ้ำใน `dm_staff` (is_active=true) | ❌ 409 |
| CID ใน `dm_staff` (is_active=false) — staff เดิมสมัครกลับมา | ✅ **UPDATE** row เดิม รอ admin อนุมัติใหม่ |
| CID ใน `dm_patient` เท่านั้น | ✅ INSERT ได้ (ย้ายสถานะ patient → staff) |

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
> `role` จะเป็น `patient` / `community` / `hospital` / `admin`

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

## Record — Patient

### POST `/record/patient`
บันทึกข้อมูลน้ำตาล/ความดันตัวเอง — `patient` เท่านั้น

**Request**
```json
{
  "blood_sugar": 120.5,
  "meal_timing": "after_meal",
  "systolic":    130,
  "diastolic":   85,
  "pulse":       72,
  "note":        "หลังอาหารเย็น"
}
```
> ต้องมีอย่างน้อย `blood_sugar` หรือ `systolic`+`diastolic`
> `meal_timing` ต้องเป็น `before_meal` หรือ `after_meal`
> `pulse`, `note` — optional

**Response**
```json
{ "success": true, "message": "บันทึกสำเร็จ", "id": 1 }
```
**Error cases:** `400` · `401` · `500`

---

### PATCH `/record/patient/:id`
แก้ไขข้อมูลที่เคยบันทึก — `patient` เท่านั้น (เฉพาะของตัวเอง)

**Request** (ส่งเฉพาะ field ที่ต้องการแก้ไข)
```json
{
  "blood_sugar": 115.0,
  "systolic":    125,
  "note":        "แก้ไขบันทึก"
}
```
**Response:** `{ "success": true, "message": "แก้ไขสำเร็จ" }`
**Error cases:** `400` · `403` ไม่มีสิทธิ์ · `404` ไม่พบ · `500`

---

### GET `/record/patient`
ดูประวัติการบันทึกน้ำตาล/ความดันของตัวเอง — `patient` เท่านั้น
(เห็นทุก record ที่มี `patient_cid` = CID ตัวเอง ไม่ว่าใครจะบันทึก)

**Query Params**
| param | default | คำอธิบาย |
|-------|---------|----------|
| `page` | 1 | หน้า |
| `limit` | 10 | จำนวนต่อหน้า |
| `date_from` | - | วันเริ่ม (YYYY-MM-DD) |
| `date_to` | - | วันสิ้นสุด (YYYY-MM-DD) |
| `time_from` | - | เวลาเริ่ม (HH:MM) |
| `time_to` | - | เวลาสิ้นสุด (HH:MM) |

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
**Error cases:** `400` date_from > date_to · `401` · `403`

---

## Record — Community / Hospital / Admin

> `community`, `hospital`, `admin` ใช้ route เดียวกัน

### GET `/record/community/check-cid?cid=...`
ตรวจสอบ CID **ก่อนลงทะเบียนให้คนไข้** ว่าสามารถดำเนินการได้หรือไม่

| กรณี | Status | ข้อความ |
|------|--------|---------|
| CID ไม่ครบ 13 หลัก | 400 | "เลขบัตรประชาชนต้องมี 13 หลัก" |
| CID อยู่ใน `dm_staff` (is_active=true) | 400 | "ไม่สามารถลงข้อมูลให้คนนี้ได้ เนื่องจากเป็นเจ้าหน้าที่" |
| CID ไม่มีใน `dm_patient` | 404 | "คนไข้คนนี้ยังไม่ถูกลงทะเบียน กรุณาลงทะเบียนให้คนไข้ก่อน" |
| CID ใน `dm_patient` และ email = NULL | 400 | "คนไข้มีการลงทะเบียนแล้ว สามารถเพิ่มข้อมูลได้เลย" |
| CID ใน `dm_patient` และมี email | 400 | "ไม่สามารถลงข้อมูลให้คนนี้ได้ เนื่องจากเจ้าตัวสามารถลงเองได้" |

**Response เมื่อพบแต่ยังไม่มี email (ลงทะเบียนให้ได้):**
```json
{
  "success": true,
  "message": "พบข้อมูลคนไข้",
  "patient": {
    "cid": "1234567890123",
    "first_name": "สมชาย",
    "last_name": "ใจดี",
    "gender": "ชาย",
    "birth_date": "1990-01-01",
    "age": 36,
    "phone": "0812345678"
  }
}
```

---

### POST `/record/community`
บันทึกข้อมูลน้ำตาล/ความดัน — `community` / `hospital` / `admin`

**Request — บันทึกของตัวเอง (ไม่ส่ง cid)**
```json
{
  "blood_sugar": 120.5,
  "meal_timing": "after_meal",
  "systolic": 130,
  "diastolic": 85,
  "pulse": 72,
  "note": ""
}
```

**Request — บันทึกให้ผู้ป่วยที่มีใน dm_patient แล้ว (email = NULL)**
```json
{
  "cid": "1234567890123",
  "blood_sugar": 120.5,
  "systolic": 130,
  "diastolic": 85
}
```

**Request — บันทึกให้ผู้ป่วยใหม่ (ยังไม่มีใน dm_patient)**
```json
{
  "cid":        "1234567890123",
  "first_name": "สมชาย",
  "last_name":  "ใจดี",
  "gender":     "ชาย",
  "birth_date": "1990-01-01",
  "age":        36,
  "phone":      "0812345678",
  "blood_sugar": 120.5,
  "systolic":    130,
  "diastolic":   85
}
```
> กรณีผู้ป่วยใหม่ → ระบบสร้าง `dm_patient` (email=NULL) ให้อัตโนมัติ

**Logic ตรวจ CID (กรณีส่ง cid)**

| กรณี | ผล |
|------|----|
| CID ใน `dm_staff` (is_active=true) | ❌ 400 "เป็นเจ้าหน้าที่" |
| CID ใน `dm_patient` และมี email | ❌ 400 "เจ้าตัวลงเองได้" |
| CID ใน `dm_patient` แต่ email = NULL | ✅ บันทึกได้เลย |
| CID ไม่มีในระบบ | ✅ ต้องส่ง patient info ครบ → สร้าง dm_patient ให้ |

**Response:** `{ "success": true, "message": "บันทึกสำเร็จ", "id": 1 }`
**Error cases:** `400` · `401` · `403` · `500`

---

### GET `/record/community`
ดูรายการที่เกี่ยวข้องกับตัวเอง — `community` / `hospital` / `admin`

**สิทธิ์การมองเห็น**

| Role | เห็นอะไร |
|------|---------|
| community / hospital | ที่ตัวเองบันทึก + ที่เคยลงเองสมัยเป็น patient (staff_id IS NULL + patient_cid = CID ตัวเอง) |
| admin | **ทุก record** ในระบบ |

**Query Params:** เหมือน `/record/patient`

**Response**
```json
{
  "success": true,
  "message": "ดึงข้อมูลสำเร็จ",
  "data": [
    {
      "id": 1,
      "patient_cid":  "1234567890123",
      "patient_name": "สมชาย ใจดี",
      "recorded_at":  "2026-11-09T10:00:00+07:00",
      "blood_sugar":  120.5,
      "meal_timing":  "after_meal",
      "systolic":     130,
      "diastolic":    85,
      "pulse":        72,
      "recorder_type":"community",
      "note":         ""
    }
  ],
  "total": 5
}
```

---

### PATCH `/record/community/:id`
แก้ไขข้อมูล — `community` / `hospital` / `admin`

**สิทธิ์แก้ไข**

| Record | แก้ได้? |
|--------|--------|
| ที่ตัวเองบันทึก (staff_id = ตัวเอง) | ✅ |
| ที่เคยลงเองสมัยเป็น patient (staff_id IS NULL + patient_cid = CID ตัวเอง) | ✅ |
| ของคนอื่น | ❌ 403 |

**Request:** ส่งเฉพาะ field ที่แก้ไข (เหมือน PATCH patient)
**Response:** `{ "success": true, "message": "แก้ไขสำเร็จ" }`
**Error cases:** `400` · `403` ไม่มีสิทธิ์ · `404` · `500`

---

## Admin

### GET `/admin/staff/pending`
รายชื่อเจ้าหน้าที่ที่รออนุมัติ (`is_active = false`) — `admin` เท่านั้น

**Query Params**
| param | default | คำอธิบาย |
|-------|---------|----------|
| `page` | 1 | หน้า |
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
อนุมัติ/ปฏิเสธบัญชีเจ้าหน้าที่ — `admin` เท่านั้น

ถ้าอนุมัติ (`is_active: true`) จะ:
1. ส่ง alert แจ้ง staff ทั้ง email และ LINE หมอพร้อม (ถ้ามี CID)
2. **migrate อัตโนมัติ**: ถ้า staff คนนี้เคยเป็น patient (CID ตรงกัน) → ปิด account patient เดิม (email=NULL, is_active=false, ลบ token)

**Request**
```json
{ "is_active": true }
```
**Response:** `{ "success": true, "message": "อนุมัติบัญชีเรียบร้อย" }`
**Error cases:** `400` · `404` · `500`

---

## การย้ายบทบาท Patient ↔ Staff

### Patient → Staff

| ขั้นตอน | รายละเอียด |
|---------|-----------|
| สมัคร staff | ใช้ CID เดิมได้ — email ตัวเองซ้ำได้ |
| ระหว่างรออนุมัติ | account patient ยังใช้งานได้ปกติ |
| **admin อนุมัติ** | ปิด account patient อัตโนมัติ: email=NULL, is_active=false, ลบ token |
| ประวัติ record | ยังอยู่ครบ (ผูกด้วย CID) · เห็นได้ในหน้า community view |

### Staff → Patient

| ขั้นตอน | รายละเอียด |
|---------|-----------|
| admin ปิด staff ก่อน | set `is_active=false` |
| สมัคร patient | ใช้ CID เดิมได้ |
| staff ที่ยัง active | ❌ ไม่สามารถสมัครเป็น patient ได้ |

### Staff กลับมาเป็น Staff อีกครั้ง

- CID ใน `dm_staff` (is_active=false) → สมัคร staff ได้ → **UPDATE row เดิม** รอ admin อนุมัติใหม่

---

## สิทธิ์ตาม Role

| Role | สิทธิ์ |
|------|--------|
| `patient` | เพิ่ม/แก้ไข/ดูข้อมูลตัวเอง |
| `community` | เพิ่ม/แก้ไข/ดูข้อมูลตัวเอง + ลงข้อมูลให้ผู้ป่วย (ที่ยังไม่มี email) |
| `hospital` | ทุกอย่างของ community + ดู dashboard |
| `admin` | ทุกอย่าง + อนุมัติ/ปิด staff + ดูทุก record + soft-delete record + รับ alert เมื่อมี staff ลงทะเบียน |

---

## Tables

| ตาราง | ใช้เก็บ |
|-------|---------|
| `dm_patient` | ข้อมูลผู้ป่วย · `email` เป็น NULL ได้ (staff ลงทะเบียนให้ก่อนสมัคร) |
| `dm_patient_token` | JWT token ผู้ป่วย |
| `dm_staff` | เจ้าหน้าที่ community/hospital/admin · `is_active=false` รอ admin อนุมัติ |
| `dm_staff_token` | JWT token เจ้าหน้าที่ |
| `dm_record` | บันทึกน้ำตาล/ความดัน · `patient_cid` คือ CID ผู้ถูกบันทึก · soft delete ด้วย `deleted_at` |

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
| 2026-11-09 | รวม auth เป็น route เดียว: `/auth/request-otp`, `/auth/verify-otp` |
| 2026-11-09 | `POST /register/staff` — ส่ง alert แจ้ง hospital admin ทุกคนหลัง register |
| 2026-11-09 | `PATCH /admin/staff/:id/status` — ส่ง alert แจ้ง staff หลังได้รับอนุมัติ |
| 2026-11-09 | เพิ่ม role `admin` แยกจาก `hospital` |
| 2026-11-09 | เพิ่ม `GET/POST/PATCH /record/patient` และ `GET/POST/PATCH /record/community` |
| 2026-11-09 | `dm_record` เปลี่ยน `patient_id FK` → `patient_cid VARCHAR(13)` |
| 2026-11-11 | `dm_patient.email` เปลี่ยนเป็น nullable — รองรับการลงทะเบียนโดย staff ก่อน |
| 2026-11-11 | `POST /register/patient` — ถ้า CID มีแล้วแต่ email=NULL → UPDATE แทน INSERT |
| 2026-11-11 | `POST /register/staff` — ถ้า CID ใน dm_staff (inactive) → UPDATE row เดิม รอ admin อนุมัติใหม่ |
| 2026-11-11 | `POST /record/community` — ตรวจ CID ใหม่: ถ้า patient มี email → reject, email=NULL → ลงได้, ไม่มีในระบบ → ต้องส่ง patient info ครบ |
| 2026-11-11 | `GET /record/community/check-cid` — ตรวจสอบ CID ก่อนลงทะเบียนให้คนไข้ |
| 2026-11-11 | `GET /record/community` — community/hospital เห็น record ตัวเอง + สมัยเป็น patient, admin เห็นทั้งหมด |
| 2026-11-11 | `PATCH /record/community/:id` — แก้ได้ทั้งที่บันทึกเอง + สมัยเป็น patient |
| 2026-11-11 | `PATCH /admin/staff/:id/status` — migrate อัตโนมัติ: ปิด account patient เดิมตอน patient→staff ได้รับอนุมัติ |
| 2026-11-11 | Register: ตรวจ email/CID ซ้ำข้ามตาราง dm_patient ↔ dm_staff ทุก case |
| 2026-11-11 | รองรับการย้ายบทบาท patient ↔ staff โดยประวัติ record ไม่หาย (ผูกด้วย CID) |
