package routes

import (
	"github.com/gofiber/fiber/v2"

	adminDelete "dm_backend/src/controllers/record/admin/delete"
	adminView   "dm_backend/src/controllers/record/admin/view"
	mw "dm_backend/src/middleware"
)

func SetupAdminRecordRoutes(app fiber.Router) {
	record := app.Group("/record", mw.AuthGuard("admin"))
	record.Get("", adminView.GetAllRecord)
	record.Delete("/:id", adminDelete.DeleteRecord)
}
