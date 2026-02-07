package main

import (
__EXTRA_IMPORTS__
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load() // load .env from project root (backend/) so env vars are set
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
__DB_INIT__
__USER_DB_INIT__
__STORE_INIT__

	r := gin.Default()

__AUTH_MIDDLEWARE__

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// API example
	r.GET("/api", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "API is running"})
	})

__CRUD_ROUTES__

__AUTH_ROUTES__

	r.Run(":" + port)
}
