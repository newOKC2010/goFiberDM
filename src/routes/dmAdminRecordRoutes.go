package routes

import (
	"github.com/gofiber/fiber/v2"

	adminDelete "dm_backend/src/controllers/record/admin/delete"
	mw "dm_backend/src/middleware"
)

func SetupAdminRecordRoutes(app fiber.Router) {
	record := app.Group("/record", mw.AuthGuard("admin"))
	record.Delete("/:id", adminDelete.DeleteRecord)
}
