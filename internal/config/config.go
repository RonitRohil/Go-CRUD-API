// Package config centralizes environment-driven configuration so nothing
// in the rest of the app reads os.Getenv directly.
package config

import (
	"fmt"
	"os"
)

// Config holds every setting the app needs at startup.
type Config struct {
	Port        string
	DatabaseURL string
}

// Load reads configuration from environment variables, applying sane
// defaults for local development. In production (or on your future Mac
// dev setup) these are typically injected by the process manager / shell
// profile / .env loader rather than hardcoded.
func Load() Config {
	return Config{
		Port:        getEnv("PORT", "8080"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/go_crud_api?sslmode=disable"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// String is handy for a one-line startup log without ever printing secrets.
func (c Config) String() string {
	return fmt.Sprintf("port=%s db=<configured>", c.Port)
}
