package routes

import (
	"github.com/gofiber/fiber/v2"

	dashboard "dm_backend/src/controllers/dashboard"
	mw "dm_backend/src/middleware"
)

func SetupDashboardDMRoutes(app fiber.Router) {
	// Dashboard — admin เท่านั้น
	dash := app.Group("/dashboard", mw.AuthGuard("admin"))
	dash.Get("", dashboard.View)
	dash.Get("/patients", dashboard.Patients)
	dash.Get("/trend", dashboard.Trend)
}
