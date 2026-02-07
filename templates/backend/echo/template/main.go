package main

import (
__EXTRA_IMPORTS__
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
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

	e := echo.New()

__AUTH_MIDDLEWARE__

	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	e.GET("/api", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"message": "API is running"})
	})

__CRUD_ROUTES__

__AUTH_ROUTES__

	_ = e.Start(":" + port)
}
