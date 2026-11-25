package routes

import (
	"database/sql"

	"github.com/gofiber/fiber/v2"

	login "dm_backend/src/controllers/auth/login"
	register "dm_backend/src/controllers/auth/register"
	statusCtrl "dm_backend/src/controllers/auth/status"
	adminApprove "dm_backend/src/controllers/users/admin/approve"
	adminView "dm_backend/src/controllers/users/admin/view"
	usersCreate "dm_backend/src/controllers/users/create"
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

	// Users — staff/admin ลงทะเบียนผู้ป่วย (role=patient, ใช้งานได้ทันที, ไม่แจ้ง admin)
	app.Post("/users-register", mw.AuthGuard("staff", "admin"), usersCreate.Create)

	// Users — admin ดูรายชื่อผู้ใช้ทั้งหมด (ไม่รวมตัวเอง) + เปลี่ยนสถานะ
	app.Get("/users", mw.AuthGuard("admin"), adminView.View)
	app.Patch("/users/:id", mw.AuthGuard("admin"), adminApprove.Approve)

}
