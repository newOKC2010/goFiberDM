package routes

import (
	"database/sql"

	"github.com/gofiber/fiber/v2"

	patientAuth "dm_backend/src/controllers/auth/patient"
	staffAuth "dm_backend/src/controllers/auth/staff"
	mw "dm_backend/src/middleware"
)

func SetupAuthDMRoutes(app fiber.Router, db *sql.DB) {
	// Auth - ผู้ป่วย
	patient := app.Group("/auth/patient")
	patient.Post("/request-otp", patientAuth.RequestOTP)
	patient.Post("/verify-otp", patientAuth.VerifyOTP)

	// Auth - เจ้าหน้าที่
	staff := app.Group("/auth/staff")
	staff.Post("/request-otp", staffAuth.RequestOTP)
	staff.Post("/verify-otp", staffAuth.VerifyOTP)

	// Protected routes (ตัวอย่าง)
	_ = mw.AuthGuard // import ไว้ใช้ใน route ถัดไป

	// TODO: เพิ่ม routes ที่ใช้ middleware
	// app.Post("/record", mw.AuthGuard("patient","community"), ...)
	// app.Get("/dashboard", mw.AuthGuard("hospital"), ...)
}
