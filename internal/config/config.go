package config

import (
	"log"

	"github.com/joho/godotenv"

	"github.com/yudhabem/banking-demo/internal/utils"
)

type Config struct {
	AppName string
	AppPort string
}

func Load() *Config {

	err := godotenv.Load()

	if err != nil {
		log.Println(".env not found, using environment variables")
	}

	cfg := &Config{
		AppName: utils.GetEnv("APP_NAME", "banking-demo"),
		AppPort: utils.GetEnv("APP_PORT", "8080"),
	}

	return cfg
}
