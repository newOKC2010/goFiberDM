package database

import (
	"database/sql"
	"log"
)

func CreateTables(db *sql.DB) error {
	schema := `
	-- Table: dm_user (ผู้ใช้ทุก role: patient | staff | admin)
	CREATE TABLE IF NOT EXISTS dm_user (
		id             BIGSERIAL PRIMARY KEY,
		cid            VARCHAR(13) NOT NULL,
		first_name     VARCHAR(100) NOT NULL,
		last_name      VARCHAR(100) NOT NULL,
		gender         VARCHAR(10),
		birth_date     DATE,
		phone          VARCHAR(20),
		email          VARCHAR(255),                        -- NULL = staff ลงทะเบียนให้ ยังไม่สมัครเอง
		role           VARCHAR(10) DEFAULT 'patient',        -- NULL = ยังไม่มี role / เพิ่ม role ใหม่ได้อิสระ
		is_active      BOOLEAN NOT NULL DEFAULT TRUE,
		otp_code       VARCHAR(10),
		otp_expires_at TIMESTAMPTZ,
		created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	-- Table: dm_user_token (JWT token ผู้ใช้)
	CREATE TABLE IF NOT EXISTS dm_user_token (
		user_id    BIGINT PRIMARY KEY REFERENCES dm_user(id) ON DELETE CASCADE,
		token      TEXT NOT NULL,
		expires_at TIMESTAMPTZ NOT NULL,
		login_last TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	-- Table: dm_record (บันทึกน้ำตาล + ความดัน)
	CREATE TABLE IF NOT EXISTS dm_record (
		id          BIGSERIAL PRIMARY KEY,
		user_id     BIGINT NOT NULL REFERENCES dm_user(id),   -- เจ้าของข้อมูล
		recorded_by BIGINT NOT NULL REFERENCES dm_user(id),   -- ผู้กรอก (= user_id ถ้ากรอกเอง)
		recorded_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		blood_sugar NUMERIC(6,1) CHECK (blood_sugar > 0),
		meal_timing VARCHAR(15) CHECK (meal_timing IN ('before_meal','after_meal')),
		systolic    SMALLINT CHECK (systolic > 0),
		diastolic   SMALLINT CHECK (diastolic > 0),
		pulse       SMALLINT CHECK (pulse > 0),
		weight      NUMERIC(5,1) CHECK (weight > 0),           -- น้ำหนัก (kg)
		waist       NUMERIC(5,1) CHECK (waist > 0),            -- รอบเอว (cm)
		height      NUMERIC(5,1) CHECK (height > 0),           -- ส่วนสูง (cm)
		note        TEXT,
		deleted_at  TIMESTAMPTZ,
		deleted_by  BIGINT REFERENCES dm_user(id)
	);

	-- เพิ่ม column ให้ตาราง dm_record ที่สร้างไว้ก่อนหน้า
	ALTER TABLE dm_record ADD COLUMN IF NOT EXISTS weight NUMERIC(5,1) CHECK (weight > 0);
	ALTER TABLE dm_record ADD COLUMN IF NOT EXISTS waist  NUMERIC(5,1) CHECK (waist > 0);
	ALTER TABLE dm_record ADD COLUMN IF NOT EXISTS height NUMERIC(5,1) CHECK (height > 0);

	-- ปรับ column ให้ตารางที่สร้างไว้ก่อนหน้า
	ALTER TABLE dm_user DROP COLUMN IF EXISTS requested_role;
	ALTER TABLE dm_user ALTER COLUMN role DROP NOT NULL;
	ALTER TABLE dm_user DROP CONSTRAINT IF EXISTS dm_user_role_check;
	ALTER TABLE dm_user DROP CONSTRAINT IF EXISTS dm_user_phone_key;
	ALTER TABLE dm_user DROP CONSTRAINT IF EXISTS dm_user_cid_key;
	ALTER TABLE dm_user DROP CONSTRAINT IF EXISTS dm_user_email_key;

	-- Index
	CREATE INDEX IF NOT EXISTS idx_dm_user_cid   ON dm_user(cid);
	CREATE INDEX IF NOT EXISTS idx_dm_user_email ON dm_user(email);
	CREATE INDEX IF NOT EXISTS idx_dm_record_user ON dm_record(user_id, recorded_at DESC) WHERE deleted_at IS NULL;
	`

	_, err := db.Exec(schema)
	if err != nil {
		log.Printf("Error creating DM tables: %v", err)
		return err
	}

	return nil
}
