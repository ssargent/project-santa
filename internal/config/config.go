package config

import (
	"fmt"
	"os"
)

// Config holds runtime settings required by the API server.
type Config struct {
	DatabaseURL string
	Port        string
}

// FromEnv reads required configuration from the environment.
func FromEnv() (Config, error) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	return Config{
		DatabaseURL: dbURL,
		Port:        port,
	}, nil
}
