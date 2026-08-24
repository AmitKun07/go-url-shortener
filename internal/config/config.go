package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port string
}

func Load() *Config {
	// Load .env file.
	// In production, environment variables may be provided
	// directly by the hosting environment.
	_ = godotenv.Load()

	port := os.Getenv("PORT")

	if port == "" {
		port = "8080"
	}

	return &Config{
		Port: port,
	}
}
