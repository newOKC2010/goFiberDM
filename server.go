package main

import (
	"log"

	cors "dm_backend/src/controllers/cors"
	conn "dm_backend/src/database"
	loadenv "dm_backend/src/loadenv"
	routes "dm_backend/src/routes"

	"github.com/gofiber/fiber/v2"
)

func main() {
	port := loadenv.LoadPort()
	if port == "" {
		log.Fatal("PORT is not set")
	}

	conn.ConnectDB()

	app := fiber.New()
	cors.CorsConfig(app)

	routes.SetupAuthDMRoutes(app, conn.DB)
	routes.SetupPatientRoutes(app)
	routes.SetupCommunityRoutes(app)
	routes.SetupAdminRecordRoutes(app)
	routes.SetupDashboardRoutes(app)

	log.Printf("DM Server started on port: %s", port)

	if err := app.Listen(":" + port); err != nil {
		log.Fatal(err)
	}
}
