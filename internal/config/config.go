package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type AppConfig struct {
	AppPort string

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string

	JWTSecret              string
	JWTExpirationMs        int64
	JWTRefreshExpirationMs int64

	GoogleOAuthClientID     string
	GoogleOAuthClientSecret string

	ResendAPIKey string
	ResendFrom   string
}

var App *AppConfig

func Load() {
	if err := godotenv.Load(); err != nil {
		log.Printf("[config] .env tidak ditemukan, pakai environment system: %v", err)
	}

	App = &AppConfig{
		AppPort: getEnv("APP_PORT", "8084"),

		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", "postgres"),
		DBName:     getEnv("DB_NAME", "bengkel"),

		JWTSecret:              getEnv("JWT_SECRET", "mySecretKey123456789012345678901234567890"),
		JWTExpirationMs:        getEnvInt("JWT_EXPIRATION_MS", 86400000),
		JWTRefreshExpirationMs: getEnvInt("JWT_REFRESH_EXPIRATION_MS", 604800000),

		GoogleOAuthClientID:     getEnv("GOOGLE_OAUTH_CLIENT_ID", ""),
		GoogleOAuthClientSecret: getEnv("GOOGLE_OAUTH_CLIENT_SECRET", ""),

		ResendAPIKey: getEnv("RESEND_API_KEY", ""),
		ResendFrom:   getEnv("RESEND_FROM", "Mitra Garasin <noreply@garasin.com>"),
	}
}

func getEnv(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}

func getEnvInt(key string, def int64) int64 {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return n
		}
	}
	return def
}
