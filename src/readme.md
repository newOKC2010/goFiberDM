# DM Backend — API

| Route | ทำอะไร |
|---|---|
| `POST /auth/register` | สมัครสมาชิก |
| `POST /auth/request-otp` | ขอ OTP ทาง email |
| `POST /auth/verify-otp` | ยืนยัน OTP → ได้ token |
| `GET /status` | เช็ค token ยังใช้ได้ไหม |
| `POST /users-register` | staff/admin ลงทะเบียนผู้ป่วย |

---

## POST /auth/register

Body (JSON):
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
- `gender`: ชาย | หญิง
- `role`: patient(ใช้ได้เลย) | staff(รอ admin อนุมัติ)
- `email` ไม่บังคับ (ไม่ใส่ = login ไม่ได้)
- `phone` ตัวเลข 10 หลัก / `cid` 13 หลัก ห้ามซ้ำ / `email` ห้ามซ้ำ
- ถ้า `cid` มีอยู่แล้วแต่ยังไม่มี email (staff ลงให้) → ต้องกรอก `birth_date` ให้ตรงในระบบ + ใส่ `email` จะได้ `{"require_otp": true}` ส่ง OTP ไป email ก่อน → ส่ง form เดิมอีกครั้งพร้อม `"otp":"xxxxxx"` เพื่อยืนยัน claim บัญชี

Response:
```json
{ "success": true, "message": "ลงทะเบียนสำเร็จ" }
```

## POST /auth/request-otp

Body (JSON):
```json
{ "email": "somchai@mail.com" }
```

Response:
```json
{ "success": true, "message": "ส่งรหัส OTP ไปยัง email เรียบร้อย" }
```

## POST /auth/verify-otp

Body (JSON):
```json
{ "email": "somchai@mail.com", "otp": "123456" }
```

Response:
```json
{ "success": true, "message": "เข้าสู่ระบบสำเร็จ", "token": "eyJhbG...", "role": "patient" }
```

## GET /status

Headers:
```
Authorization: Bearer eyJhbG...
```

Response:
```json
{ "success": true, "user": { "id": 1, "email": "somchai@mail.com", "role": "patient" } }
```

## POST /users-register  (ต้อง login เป็น staff/admin)

Headers: `Authorization: Bearer <token>`

Body (JSON) — เหมือน register แต่**ไม่มี `role`** (fix `patient`):
```json
{
  "cid": "1234567890123",
  "first_name": "สมชาย",
  "last_name": "ใจดี",
  "gender": "ชาย",
  "birth_date": "15-01-1990",
  "phone": "0812345678",
  "email": ""
}
```
- ใช้งานได้ทันที ไม่แจ้ง admin
- คนไข้สมัครเองทีหลังผ่าน `/auth/register` จะ update ข้อมูลเข้า row เดิมได้

Response:
```json
{ "success": true, "message": "เพิ่มข้อมูลผู้ป่วยสำเร็จ" }
```

---

error ทุก route: `{ "success": false, "message": "เหตุผล" }`
