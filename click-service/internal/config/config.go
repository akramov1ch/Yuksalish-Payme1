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
}

func LoadConfig() (*Config, error) {
	// .env faylni yuklash (agar mavjud bo'lsa)
	_ = godotenv.Load()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return nil, fmt.Errorf("DATABASE_URL environment variable is not set")
	}

	paymeAddr := os.Getenv("PAYME_SERVICE_ADDR")
	if paymeAddr == "" {
		return nil, fmt.Errorf("PAYME_SERVICE_ADDR environment variable is not set")
	}

	appPort := os.Getenv("APP_PORT")
	if appPort == "" {
		appPort = "9001" // Default port
	}

	return &Config{
		AppPort:          appPort,
		DatabaseURL:      dbURL,
		PaymeServiceAddr: paymeAddr,
	}, nil
}