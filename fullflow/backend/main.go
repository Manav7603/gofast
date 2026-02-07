package main

import (
	"log"


	"github.com/gin-contrib/cors"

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

	if err := initDB(); err != nil {
		log.Fatal(err)
	}


	if err := initUsers(); err != nil {
		log.Fatal(err)
	}


	s, err := NewPostgresStore(DB)
	if err != nil {
		log.Fatal(err)
	}
	store = s


	r := gin.Default()

	r.Use(cors.Default())


	r.Use(RequestLogMiddleware())


	r.Use(AuthMiddleware())


	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// API example
	r.GET("/api", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "API is running"})
	})


	// CRUD: items
	items := r.Group("/api/items")
	{
		items.GET("", listItemsGin)
		items.GET("/:id", getItemGin)
		items.POST("", createItemGin)
		items.PUT("/:id", updateItemGin)
		items.DELETE("/:id", deleteItemGin)
	}



	r.GET("/auth/google", HandleGoogleLogin)
	r.GET("/auth/google/callback", HandleGoogleCallback)
	r.GET("/auth/me", HandleAuthMe)
	r.POST("/auth/refresh", HandleRefresh)


	r.Run(":" + port)
}
