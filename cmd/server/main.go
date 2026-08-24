package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"go-url-shortener/internal/config"
)

func main() {
	// Load application configuration.
	cfg := config.Load()

	// Create Gin router.
	router := gin.Default()

	// Health check endpoint.
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	// Start HTTP server.
	serverAddress := ":" + cfg.Port

	fmt.Printf("Server running on http://localhost%s\n", serverAddress)

	if err := router.Run(serverAddress); err != nil {
		panic(err)
	}
}
