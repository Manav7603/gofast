package main

import (
__EXTRA_IMPORTS__
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load() // load .env from backend/ so env vars are set
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
__DB_INIT__
__USER_DB_INIT__
__STORE_INIT__

	app := fiber.New()

__AUTH_MIDDLEWARE__

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	app.Get("/api", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"message": "API is running"})
	})

__CRUD_ROUTES__

__AUTH_ROUTES__

	_ = app.Listen(":" + port)
}
