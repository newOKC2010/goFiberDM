package routes

import (
	"database/sql"

	"github.com/gofiber/fiber/v2"

	login "dm_backend/src/controllers/auth/login"
	registerPatient "dm_backend/src/controllers/auth/register/patient"
	registerStaff "dm_backend/src/controllers/auth/register/staff"
	statusCtrl "dm_backend/src/controllers/auth/status"
	adminCtrl "dm_backend/src/controllers/auth/admin"
	mw "dm_backend/src/middleware"
)

func SetupAuthDMRoutes(app fiber.Router, db *sql.DB) {
	// Auth — ทุก role ใช้ route เดียวกัน (ค้นหาจาก email อัตโนมัติ)
	auth := app.Group("/auth")
	auth.Post("/request-otp", login.RequestOTP)
	auth.Post("/verify-otp", login.VerifyOTP)

	// Register — แยกตาม type
	app.Post("/register/patient", registerPatient.Register)
	app.Post("/register/staff", registerStaff.Register)

	// Status — ตรวจสอบ token (ทุก role เข้าได้)
	app.Get("/status", mw.AuthGuard("patient", "community", "hospital", "admin"), statusCtrl.CheckStatus)

	// Admin — admin เท่านั้น
	admin := app.Group("/admin", mw.AuthGuard("admin"))
	admin.Get("/staff/pending", adminCtrl.GetPendingStaff)
	admin.Patch("/staff/:id/status", adminCtrl.UpdateStaffStatus)
}
