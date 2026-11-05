package routes

import (
	"database/sql"

	"github.com/gofiber/fiber/v2"

	patientAuth "dm_backend/src/controllers/auth/patient"
	staffAuth "dm_backend/src/controllers/auth/staff"
	statusCtrl "dm_backend/src/controllers/status"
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

	// Status — ตรวจสอบ token (ทุก role เข้าได้)
	app.Get("/status", mw.AuthGuard("patient", "community", "hospital"), statusCtrl.CheckStatus)

	// TODO: เพิ่ม routes ถัดไป
	// app.Post("/record",    mw.AuthGuard("patient","community"), ...)
	// app.Get("/dashboard",  mw.AuthGuard("hospital"), ...)
}
