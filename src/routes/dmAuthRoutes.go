package routes

import (
	"database/sql"

	"github.com/gofiber/fiber/v2"

	patientAuth "dm_backend/src/controllers/auth/patient"
	registerPatient "dm_backend/src/controllers/auth/register/patient"
	registerStaff "dm_backend/src/controllers/auth/register/staff"
	staffAuth "dm_backend/src/controllers/auth/staff"
	statusCtrl "dm_backend/src/controllers/auth/status"
	adminCtrl "dm_backend/src/controllers/auth/admin"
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

	// Register
	app.Post("/register/patient", registerPatient.Register)
	app.Post("/register/staff", registerStaff.Register)

	// Status — ตรวจสอบ token (ทุก role เข้าได้)
	app.Get("/status", mw.AuthGuard("patient", "community", "hospital"), statusCtrl.CheckStatus)

	// Admin — hospital เท่านั้น
	admin := app.Group("/admin", mw.AuthGuard("hospital"))
	admin.Get("/staff/pending",      adminCtrl.GetPendingStaff)
	admin.Patch("/staff/:id/status", adminCtrl.UpdateStaffStatus)


}
