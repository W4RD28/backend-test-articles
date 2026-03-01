package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	App    AppConfig
	DB     DBConfig
	Logger LoggerConfig
	JWT    JWTConfig
}

func LoadConfig() Config {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using env vars")
	}

	return Config{
		App:    LoadAppConfig(),
		DB:     LoadDBConfig(),
		Logger: LoadLoggerConfig(),
		JWT:    LoadJWTConfig(),
	}
}

func getEnv(key, fallback string) string {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	return val
}
