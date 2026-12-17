package routes

import (
	"database/sql"
	"time"

	"github.com/gofiber/fiber/v2"

	login "dm_backend/src/controllers/auth/login"
	register "dm_backend/src/controllers/auth/register"
	statusCtrl "dm_backend/src/controllers/auth/status"
	adminApprove "dm_backend/src/controllers/users/admin/approve"
	adminView "dm_backend/src/controllers/users/admin/view"
	usersCreate "dm_backend/src/controllers/users/create"
	mw "dm_backend/src/middleware"
	rl "dm_backend/src/middleware/rateLimit"
)

func SetupAuthDMRoutes(app fiber.Router, db *sql.DB) {
	// Auth — ทุก role ใช้ route เดียวกัน (ค้นหาจาก email อัตโนมัติ)
	auth := app.Group("/auth")
	// request-otp จำกัดตาม email (กัน spam ส่ง OTP) — verify-otp/register จำกัดตาม IP (กัน brute-force)
	auth.Post("/register", rl.RateLimitByIP(5, 15*time.Minute), register.Register)
	auth.Post("/request-otp", rl.RateLimitByEmail(5, 15*time.Minute), login.RequestOTP)
	auth.Post("/verify-otp", rl.RateLimitByIP(10, 5*time.Minute), login.VerifyOTP)

	// Status — ตรวจสอบ token (ทุก role เข้าได้, frontend เรียกบ่อย → limit หลวม)
	app.Get("/status", mw.AuthGuard("patient", "staff", "admin"), rl.RateLimitByUser(120, time.Minute), statusCtrl.CheckStatus)

	// Users — staff/admin ลงทะเบียนผู้ป่วย (role=patient, ใช้งานได้ทันที, ไม่แจ้ง admin)
	app.Post("/users-register", mw.AuthGuard("staff", "admin"), rl.RateLimitByUser(20, time.Minute), usersCreate.Create)

	// Users — admin ดูรายชื่อผู้ใช้ทั้งหมด (ไม่รวมตัวเอง) + เปลี่ยนสถานะ
	app.Get("/users", mw.AuthGuard("admin"), rl.RateLimitByUser(60, time.Minute), adminView.View)
	app.Patch("/users/:id", mw.AuthGuard("admin"), rl.RateLimitByUser(30, time.Minute), adminApprove.Approve)

}
