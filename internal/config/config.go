package config

import (
	"log"

	"github.com/joho/godotenv"

	"github.com/yudhabem/banking-demo/internal/utils"
)

type Config struct {
	AppName string
	AppPort string

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string

	// OpenTelemetry
	ServiceName string
	OTLPEndpoint string
	AppEnv       string
}

func Load() *Config {

	err := godotenv.Load()
	if err != nil {
		log.Println(".env not found, using environment variables")
	}

	return &Config{
		AppName: utils.GetEnv("APP_NAME", "banking-demo"),
		AppPort: utils.GetEnv("APP_PORT", "8080"),

		DBHost:     utils.GetEnv("DB_HOST", "localhost"),
		DBPort:     utils.GetEnv("DB_PORT", "5432"),
		DBUser:     utils.GetEnv("DB_USER", "postgres"),
		DBPassword: utils.GetEnv("DB_PASSWORD", "postgres"),
		DBName:     utils.GetEnv("DB_NAME", "banking"),

		// OpenTelemetry
		ServiceName:  utils.GetEnv("OTEL_SERVICE_NAME", "banking-demo"),
		OTLPEndpoint: utils.GetEnv("OTEL_EXPORTER_OTLP_ENDPOINT", "localhost:4318"),
		AppEnv:       utils.GetEnv("APP_ENV", "development"),
	}
}
