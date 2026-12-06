package config

import (
	"os"

	"github.com/joho/godotenv"
)

// Config holds application runtime settings.
type Config struct {
	Port        string
	DBPath      string
	DatabaseURL string
	JWTSecret   string
	SeedOnStart bool
	AutoMigrate bool
}

// Load reads configuration from .env (if present) and environment variables.
func Load() Config {
	_ = godotenv.Load()

	autoMigrateDefault := "true"
	if os.Getenv("VERCEL") != "" {
		autoMigrateDefault = "false"
	}

	return Config{
		Port:        getEnv("PORT", "8080"),
		DBPath:      getEnv("DB_PATH", "cbt.db"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		JWTSecret:   getEnv("JWT_SECRET", "cbt-sekolah-super-secret-key-2026"),
		SeedOnStart: getEnv("SEED_ON_START", "true") == "true",
		AutoMigrate: getEnv("AUTO_MIGRATE", autoMigrateDefault) == "true",
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
