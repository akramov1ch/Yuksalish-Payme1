package config

import (
	"github.com/joho/godotenv"
	"os"
)

type Config struct {
	AppPort             string
	PaymeServiceAddress string
	ClickServiceAddress string
	NBUServiceAddress   string
	NBUAPIKey           string
	CertFilePath        string
	KeyFilePath         string
	PaymeLogin          string
	PaymePassword       string

	// Click sozlamalari
	ClickServiceId      string
	ClickMerchantId     string
	ClickSecretKey      string
	ClickMerchantUserId string
}

func LoadConfig() (*Config, error) {
	_ = godotenv.Load()

	return &Config{
		AppPort:             getEnv("API_GATEWAY_PORT", "8443"),
		PaymeServiceAddress: getEnv("PAYME_GRPC_SERVICE_ADDR", "localhost:9000"),
		ClickServiceAddress: getEnv("CLICK_GRPC_SERVICE_ADDR", "click-service:9001"),
		NBUServiceAddress:   getEnv("NBU_SERVICE_ADDR", "http://nbu-service:9010"),
		NBUAPIKey:           getEnv("NBU_API_KEY", ""),
		CertFilePath:        getEnv("CERT_FILE_PATH", "cert.pem"),
		KeyFilePath:         getEnv("KEY_FILE_PATH", "key.pem"),
		PaymeLogin:          getEnv("PAYME_LOGIN", ""),
		PaymePassword:       getEnv("PAYME_PASSWORD", ""),

		// Yangi Click kalitlarini yuklaymiz
		ClickServiceId:      getEnv("CLICK_SERVICE_ID", ""),
		ClickMerchantId:     getEnv("CLICK_MERCHANT_ID", ""),
		ClickSecretKey:      getEnv("CLICK_SECRET_KEY", ""),
		ClickMerchantUserId: getEnv("CLICK_MERCHANT_USER_ID", ""),
	}, nil
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
