package database

import (
	"database/sql"
	"log"
)

func CreateTables(db *sql.DB) error {
	schema := `
	-- Table: dm_patient (ข้อมูลผู้ป่วย DM)
	CREATE TABLE IF NOT EXISTS dm_patient (
		id             BIGSERIAL    PRIMARY KEY,
		cid            VARCHAR(13)  UNIQUE,
		first_name     VARCHAR(100) NOT NULL,
		last_name      VARCHAR(100) NOT NULL,
		gender         VARCHAR(10)  NOT NULL,        -- 'ชาย' | 'หญิง' | 'อื่นๆ'
		birth_date     DATE,
		age            SMALLINT,                    -- อายุ (ปี)
		phone          VARCHAR(20),
		email          VARCHAR(255) UNIQUE NOT NULL, -- ใช้ login
		is_active      BOOLEAN      NOT NULL DEFAULT TRUE,
		otp_code       VARCHAR(10),
		otp_expires_at TIMESTAMPTZ,
		created_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
		updated_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW()
	);

	-- Table: dm_patient_token (JWT token ผู้ป่วย)
	CREATE TABLE IF NOT EXISTS dm_patient_token (
		id         BIGSERIAL   PRIMARY KEY,
		patient_id BIGINT      NOT NULL UNIQUE REFERENCES dm_patient(id) ON DELETE CASCADE,
		token      TEXT        NOT NULL,
		expires_at TIMESTAMPTZ NOT NULL,
		login_last TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	-- Table: dm_staff (เจ้าหน้าที่ชุมชน + เจ้าหน้าที่โรงพยาบาล)
	CREATE TABLE IF NOT EXISTS dm_staff (
		id             BIGSERIAL    PRIMARY KEY,
		cid            VARCHAR(13)  UNIQUE,
		first_name     VARCHAR(100) NOT NULL,
		last_name      VARCHAR(100) NOT NULL,
		role           VARCHAR(20)  NOT NULL,     -- 'community' | 'hospital'
		facility_code  VARCHAR(20),              -- รหัสสถานพยาบาล
		facility_name  VARCHAR(255),             -- ชื่อสถานพยาบาล
		email          VARCHAR(255) UNIQUE NOT NULL, -- ใช้ login
		is_active      BOOLEAN      NOT NULL DEFAULT FALSE, -- รอ admin อนุมัติ
		otp_code       VARCHAR(10),
		otp_expires_at TIMESTAMPTZ,
		created_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
		updated_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW()
	);

	-- Table: dm_staff_token (JWT token เจ้าหน้าที่)
	CREATE TABLE IF NOT EXISTS dm_staff_token (
		id         BIGSERIAL   PRIMARY KEY,
		staff_id   BIGINT      NOT NULL UNIQUE REFERENCES dm_staff(id) ON DELETE CASCADE,
		token      TEXT        NOT NULL,
		expires_at TIMESTAMPTZ NOT NULL,
		login_last TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	-- Table: dm_record (บันทึกน้ำตาล + ความดัน)
	CREATE TABLE IF NOT EXISTS dm_record (
		id            BIGSERIAL   PRIMARY KEY,
		patient_id    BIGINT      NOT NULL REFERENCES dm_patient(id) ON DELETE CASCADE,
		recorded_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),

		-- น้ำตาลปลายนิ้ว
		blood_sugar   NUMERIC(6,1),              -- mg/dL
		meal_timing   VARCHAR(15),               -- 'before_meal' | 'after_meal'

		-- ความดันโลหิต
		systolic      SMALLINT,                  -- mmHg ตัวบน (Sys)
		diastolic     SMALLINT,                  -- mmHg ตัวล่าง (Dia)
		pulse         SMALLINT,                  -- bpm ชีพจร (ไม่บังคับ)

		-- ผู้บันทึก
		recorder_type VARCHAR(20) NOT NULL DEFAULT 'self', -- 'self' | 'community' | 'hospital'
		staff_id      BIGINT      REFERENCES dm_staff(id), -- NULL ถ้า recorder_type='self'

		note          TEXT,
		created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),

		-- Soft delete
		deleted_at    TIMESTAMPTZ,                          -- NULL = ยังไม่ถูกลบ
		deleted_by    BIGINT REFERENCES dm_staff(id)        -- id ของ staff ที่ลบ
	);

	-- Migrate: เพิ่ม column สำหรับตารางที่มีอยู่แล้ว
	ALTER TABLE dm_record ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ;
	ALTER TABLE dm_record ADD COLUMN IF NOT EXISTS deleted_by BIGINT REFERENCES dm_staff(id);

	-- Index
	CREATE INDEX IF NOT EXISTS idx_dm_patient_cid         ON dm_patient(cid);
	CREATE INDEX IF NOT EXISTS idx_dm_patient_email        ON dm_patient(email);
	CREATE INDEX IF NOT EXISTS idx_dm_patient_token_pid   ON dm_patient_token(patient_id);
	CREATE INDEX IF NOT EXISTS idx_dm_staff_cid           ON dm_staff(cid);
	CREATE INDEX IF NOT EXISTS idx_dm_staff_role          ON dm_staff(role);
	CREATE INDEX IF NOT EXISTS idx_dm_staff_token_sid     ON dm_staff_token(staff_id);
	CREATE INDEX IF NOT EXISTS idx_dm_record_patient_id   ON dm_record(patient_id);
	CREATE INDEX IF NOT EXISTS idx_dm_record_recorded_at  ON dm_record(recorded_at);
	CREATE INDEX IF NOT EXISTS idx_dm_record_staff_id     ON dm_record(staff_id);
	CREATE INDEX IF NOT EXISTS idx_dm_record_deleted_at   ON dm_record(deleted_at);
	`

	_, err := db.Exec(schema)
	if err != nil {
		log.Printf("Error creating DM tables: %v", err)
		return err
	}

	return nil
}
