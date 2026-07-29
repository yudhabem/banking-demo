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
}

func Load() *Config {

	err := godotenv.Load()

	if err != nil {
		log.Println(".env not found, using environment variables")
	}

	cfg := &Config{
		AppName: utils.GetEnv("APP_NAME", "banking-demo"),
		AppPort: utils.GetEnv("APP_PORT", "8080"),
		DBHost:     utils.GetEnv("DB_HOST", "localhost"),
		DBPort:     utils.GetEnv("DB_PORT", "5432"),
		DBUser:     utils.GetEnv("DB_USER", "postgres"),
		DBPassword: utils.GetEnv("DB_PASSWORD", "postgres"),
		DBName:     utils.GetEnv("DB_NAME", "banking"),
	}

	return cfg
}
