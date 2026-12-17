package routes

import (
	"time"

	"github.com/gofiber/fiber/v2"

	patientAdd "dm_backend/src/controllers/record/patient/add"
	patientEdit "dm_backend/src/controllers/record/patient/edit"
	patientView "dm_backend/src/controllers/record/patient/view"
	staffAdd "dm_backend/src/controllers/record/staffAdmin/add"
	staffEdit "dm_backend/src/controllers/record/staffAdmin/edit"
	staffView "dm_backend/src/controllers/record/staffAdmin/view"
	mw "dm_backend/src/middleware"
	rl "dm_backend/src/middleware/rateLimit"
)

// read = ดึงข้อมูล (60/นาที), write = บันทึก/แก้ไข (20/นาที) — ต่อ user ต่อ path
func SetupRecordDMRoutes(app fiber.Router) {
	// Patient — ดู/บันทึกข้อมูลของตัวเอง
	patient := app.Group("/record/patient/myself", mw.AuthGuard("patient", "staff", "admin"))
	patient.Get("", rl.RateLimitByUser(60, time.Minute), patientView.View)
	patient.Post("", rl.RateLimitByUser(20, time.Minute), patientAdd.Add)
	patient.Patch("/:id", rl.RateLimitByUser(20, time.Minute), patientEdit.Edit)

	// รายการบันทึกทั้งหมด — admin เท่านั้น
	app.Get("/record/staff", mw.AuthGuard("admin"), rl.RateLimitByUser(60, time.Minute), staffView.View)

	// Staff/Admin — ดู/บันทึกข้อมูลให้ผู้ป่วย (หา user จาก cid)
	staff := app.Group("/record/staff", mw.AuthGuard("staff", "admin"))
	staff.Get("/mine", rl.RateLimitByUser(60, time.Minute), staffView.ViewMine)
	staff.Get("/patients", rl.RateLimitByUser(30, time.Minute), staffView.ViewPatients)
	staff.Post("", rl.RateLimitByUser(20, time.Minute), staffAdd.Add)
	staff.Patch("/:id", rl.RateLimitByUser(20, time.Minute), staffEdit.Edit)
}
