// Package config centralizes environment-driven configuration so nothing
// in the rest of the app reads os.Getenv directly.
package config

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

// Config holds every setting the app needs at startup.
type Config struct {
	Port        string
	DatabaseURL string
}

// Load reads configuration from environment variables, applying sane
// defaults for local development. It first attempts to load a .env file
// from the current working directory via godotenv — this is what makes
// editing .env actually take effect on the next `go run`, instead of
// silently doing nothing. In real production deployments (or your future
// Mac dev setup, if you switch to exporting vars in .zshrc) the process
// manager / shell profile injects real environment variables directly, so
// a missing .env file here is NOT an error — godotenv.Load()'s error is
// deliberately ignored for that reason.
func Load() Config {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, relying on real environment variables")
	}

	return Config{
		Port:        getEnv("PORT", "8080"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://postgres:ronit123@localhost:5432/go_crud_api?sslmode=disable"),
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
