package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort          string
	DatabaseURL      string
	PaymeServiceAddr string
	APIKey           string
}

func LoadConfig() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		AppPort:          getEnv("APP_PORT", "9010"),
		DatabaseURL:      os.Getenv("DATABASE_URL"),
		PaymeServiceAddr: os.Getenv("PAYME_SERVICE_ADDR"),
		APIKey:           os.Getenv("NBU_API_KEY"),
	}

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL environment variable is not set")
	}
	if cfg.PaymeServiceAddr == "" {
		return nil, fmt.Errorf("PAYME_SERVICE_ADDR environment variable is not set")
	}
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("NBU_API_KEY environment variable is not set")
	}
	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
