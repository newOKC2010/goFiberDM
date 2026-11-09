package routes

import (
	"github.com/gofiber/fiber/v2"

	patientAdd  "dm_backend/src/controllers/record/patient/add"
	patientEdit "dm_backend/src/controllers/record/patient/edit"
	patientView "dm_backend/src/controllers/record/patient/view"
	mw "dm_backend/src/middleware"
)

func SetupPatientRoutes(app fiber.Router) {
	record := app.Group("/record/patient", mw.AuthGuard("patient"))
	record.Get("",       patientView.GetRecord)
	record.Post("",      patientAdd.AddRecord)
	record.Patch("/:id", patientEdit.EditRecord)
}
