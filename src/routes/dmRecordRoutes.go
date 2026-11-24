package routes

import (
	"github.com/gofiber/fiber/v2"

	patientAdd "dm_backend/src/controllers/record/patient/add"
	patientEdit "dm_backend/src/controllers/record/patient/edit"
	patientView "dm_backend/src/controllers/record/patient/view"
	mw "dm_backend/src/middleware"
)

func SetupRecordDMRoutes(app fiber.Router) {
	// Patient — ดู/บันทึกข้อมูลของตัวเอง
	patient := app.Group("/record/patient", mw.AuthGuard("patient"))
	patient.Get("", patientView.View)
	patient.Post("", patientAdd.Add)
	patient.Patch("/:id", patientEdit.Edit)
}
