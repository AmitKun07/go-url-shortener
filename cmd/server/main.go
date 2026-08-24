package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"go-url-shortener/internal/config"
	"go-url-shortener/internal/database"
)

func main() {
	// Load application configuration.
	cfg := config.Load()

	// Connect to PostgreSQL.
	db, err := database.NewPostgresPool(cfg.DatabaseURL)
	if err != nil {
		panic(fmt.Errorf("failed to connect to database: %w", err))
	}

	// Close the database pool when the application exits.
	defer db.Close()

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
