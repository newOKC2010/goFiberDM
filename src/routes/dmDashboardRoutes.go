package routes

import (
	"github.com/gofiber/fiber/v2"

	dashboard "dm_backend/src/controllers/record/dashboard"
	mw "dm_backend/src/middleware"
)

func SetupDashboardRoutes(app fiber.Router) {
	app.Get("/dashboard", mw.AuthGuard("hospital", "admin"), dashboard.GetDashboard)
}
