package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppName  string
	AppEnv   string
	AppPort  string
	LogLevel string
	MongoURI string
	MongoDB  string
}

func Load() *Config {
	// Load .env only for local/dev
	if os.Getenv("APP_ENV") == "" {
		if err := godotenv.Load(); err != nil {
			log.Println("No .env file found, relying on environment variables")
		}
	}

	cfg := &Config{
		AppName:  getEnv("APP_NAME", "connect-backend"),
		AppEnv:   getEnv("APP_ENV", "local"),
		AppPort:  getEnv("APP_PORT", "8080"),
		LogLevel: getEnv("LOG_LEVEL", "info"),
		MongoURI: getEnv("MONGO_URI", "mongodb://localhost:27017"),
		MongoDB:  getEnv("MONGO_DB", "appdb"),

	}

	log.Printf("Config loaded: env=%s port=%s\n", cfg.AppEnv, cfg.AppPort)

	return cfg
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
