package main

import (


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



	store = NewMemoryStore()


	r := gin.Default()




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




	r.Run(":" + port)
}
