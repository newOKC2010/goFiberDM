package routes

import (
	"github.com/gofiber/fiber/v2"

	patientAdd "dm_backend/src/controllers/record/patient/add"
	patientEdit "dm_backend/src/controllers/record/patient/edit"
	patientView "dm_backend/src/controllers/record/patient/view"
	staffAdd "dm_backend/src/controllers/record/staffAdmin/add"
	staffEdit "dm_backend/src/controllers/record/staffAdmin/edit"
	staffView "dm_backend/src/controllers/record/staffAdmin/view"
	mw "dm_backend/src/middleware"
)

func SetupRecordDMRoutes(app fiber.Router) {
	// Patient — ดู/บันทึกข้อมูลของตัวเอง
	patient := app.Group("/record/patient/myself", mw.AuthGuard("patient", "staff", "admin"))
	patient.Get("", patientView.View)
	patient.Post("", patientAdd.Add)
	patient.Patch("/:id", patientEdit.Edit)

	// Staff/Admin — ดู/บันทึกข้อมูลให้ผู้ป่วย (หา user จาก cid)
	staff := app.Group("/record/staff", mw.AuthGuard("staff", "admin"))
	staff.Get("", staffView.View)
	staff.Get("/mine", staffView.ViewMine)
	staff.Post("", staffAdd.Add)
	staff.Patch("/:id", staffEdit.Edit)
}
