package routes

import (
	"github.com/gofiber/fiber/v2"

	dashboard "dm_backend/src/controllers/dashboard"
	mw "dm_backend/src/middleware"
)

func SetupDashboardDMRoutes(app fiber.Router) {
	// Dashboard — admin เท่านั้น
	app.Get("/dashboard", mw.AuthGuard("admin"), dashboard.View)
}
