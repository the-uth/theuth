package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Port         string
	DatabasePath string
	GeminiAPIKey string
	GeminiModel  string
	FetchTimeout time.Duration
	AITimeout    time.Duration
}

func Load() (Config, error) {
	if err := loadDotEnv(".env"); err != nil {
		return Config{}, err
	}
	return Config{
		Port:         env("PORT", "8080"),
		DatabasePath: env("DATABASE_PATH", "storage/database.sqlite"),
		GeminiAPIKey: os.Getenv("GEMINI_API_KEY"),
		GeminiModel:  env("GEMINI_MODEL", "gemini-2.5-flash"),
		FetchTimeout: durationEnv("FETCH_TIMEOUT_SECONDS", 20),
		AITimeout:    durationEnv("AI_TIMEOUT_SECONDS", 45),
	}, nil
}

func loadDotEnv(path string) error {
	if err := godotenv.Load(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("load environment file %q: %w", path, err)
	}
	return nil
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func durationEnv(key string, fallback int) time.Duration {
	value, err := strconv.Atoi(os.Getenv(key))
	if err != nil || value < 1 {
		value = fallback
	}
	return time.Duration(value) * time.Second
}
