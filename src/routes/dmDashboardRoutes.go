package routes

import (
	"time"

	"github.com/gofiber/fiber/v2"

	dashboard "dm_backend/src/controllers/dashboard"
	mw "dm_backend/src/middleware"
	rl "dm_backend/src/middleware/rateLimit"
)

func SetupDashboardDMRoutes(app fiber.Router) {
	// แนวโน้ม — ทุก role (patient/staff บังคับดูเฉพาะข้อมูลตัวเอง, query หนัก → จำกัดกว่าปกติ)
	app.Get("/dashboard/trend", mw.AuthGuard("patient", "staff", "admin"),
		rl.RateLimitByUser(30, time.Minute), dashboard.Trend)

	// Dashboard — admin เท่านั้น
	dash := app.Group("/dashboard", mw.AuthGuard("admin"), rl.RateLimitByUser(60, time.Minute))
	dash.Get("", dashboard.View)
	dash.Get("/patients", dashboard.Patients)
}
