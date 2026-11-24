# DM Backend — API

| Route | ทำอะไร |
|---|---|
| `POST /auth/register` | สมัครสมาชิก |
| `POST /auth/request-otp` | ขอ OTP ทาง email |
| `POST /auth/verify-otp` | ยืนยัน OTP → ได้ token |
| `GET /status` | เช็ค token ยังใช้ได้ไหม |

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
- `phone` ตัวเลข 10 หลัก ห้ามซ้ำ / `cid` 13 หลัก ห้ามซ้ำ / `email` ห้ามซ้ำ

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

---

error ทุก route: `{ "success": false, "message": "เหตุผล" }`
