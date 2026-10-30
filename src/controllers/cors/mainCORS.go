package cors

import (
	"strings"

	loadenv "dm_backend/src/loadenv"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func CorsConfig(app fiber.Router) {
	cfg := loadenv.LoadCORS()
	app.Use(cors.New(cors.Config{
		AllowOrigins:     strings.Join(cfg.Origins, ","),
		AllowCredentials: cfg.Credentials,
		AllowMethods:     strings.Join(cfg.Methods, ","),
		AllowHeaders:     strings.Join(cfg.Headers, ","),
	}))
}
