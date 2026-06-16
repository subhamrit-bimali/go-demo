package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DBHost string
	DBPort string
	DBUser string
	DBPassword string
	DBName string
	JWTSecret string
	Port string
}

func Load() (*Config, error){
	_ = godotenv.Load()
	cfg:= &Config{
		DBHost: getEnv("DB_HOST", "localhost"),
		DBPort: getEnv("DB_PORT", "5432"),
		DBUser: getEnv("DB_USER", "subhamrit"),
		DBPassword: getEnv("DB_PASSWORD", "subhamrit"),
		DBName: getEnv("DB_NAME", "go-demo"),
		JWTSecret: getEnv("JWT_SECRET", "secret"),
		Port: getEnv("PORT", "8080"),
	}

	return cfg, nil
}

func getEnv(key string, fallback string) string {
		if value := os.Getenv(key); value != ""{
			return value
		}
		return fallback
	}

