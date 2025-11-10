package config

import (
	"fmt"
	"os"
)

// Config holds the application configuration
type Config struct {
	AuthToken      string
	Port           string
	AllowedOrigins []string
	Development    bool
}

// Load reads configuration from environment variables
func Load() (*Config, error) {
	authToken := os.Getenv("AUTH_TOKEN")
	if authToken == "" {
		return nil, fmt.Errorf("AUTH_TOKEN environment variable is not set")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// CORS: localhost for development, no external origins needed since backend is internal
	allowedOrigins := []string{"http://localhost:3000", "http://localhost:5080"}

	isDev := os.Getenv("DEVELOPMENT") == "true"

	return &Config{
		AuthToken:      authToken,
		Port:           port,
		AllowedOrigins: allowedOrigins,
		Development:    isDev,
	}, nil
}
