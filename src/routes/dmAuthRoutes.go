package routes

import (
	"database/sql"

	"github.com/gofiber/fiber/v2"

	login "dm_backend/src/controllers/auth/login"
	register "dm_backend/src/controllers/auth/register"
	statusCtrl "dm_backend/src/controllers/auth/status"
	mw "dm_backend/src/middleware"
)

func SetupAuthDMRoutes(app fiber.Router, db *sql.DB) {
	// Auth — ทุก role ใช้ route เดียวกัน (ค้นหาจาก email อัตโนมัติ)
	auth := app.Group("/auth")
	auth.Post("/register", register.Register)
	auth.Post("/request-otp", login.RequestOTP)
	auth.Post("/verify-otp", login.VerifyOTP)

	// Status — ตรวจสอบ token (ทุก role เข้าได้)
	app.Get("/status", mw.AuthGuard("patient", "staff", "admin"), statusCtrl.CheckStatus)

}
