package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	// Server
	Port    string
	GoEnv   string

	// Database
	DatabaseURL string

	// Redis
	RedisURL string

	// Auth
	JWTSecret        string
	JWTRefreshSecret string
	JWTExpiryMinutes int
	RefreshExpiryDays int

	// Encryption
	EncryptionKey string

	// MinIO
	MinIOEndpoint   string
	MinIORootUser   string
	MinIORootPass   string
	MinIOBucketDocs string

	// Typesense
	TypesenseHost   string
	TypesenseAPIKey string

	// WhatsApp
	WhatsAppToken         string
	WhatsAppPhoneNumberID string
	WhatsAppVerifyToken   string

	// GePG
	GePGServiceID string
	GePGSPCode    string
	GePGAPIURL    string

	// Exchange rate
	BOTExchangeRateURL string

	// Email
	SMTPHost     string
	SMTPPort     int
	SMTPUser     string
	SMTPPassword string
	SMTPFrom     string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	smtpPort, _ := strconv.Atoi(getEnv("SMTP_PORT", "587"))

	cfg := &Config{
		Port:    getEnv("PORT", "8080"),
		GoEnv:   getEnv("GO_ENV", "production"),

		DatabaseURL: mustGetEnv("DATABASE_URL"),
		RedisURL:    getEnv("REDIS_URL", "redis://localhost:6379"),

		JWTSecret:         mustGetEnv("JWT_SECRET"),
		JWTRefreshSecret:  getEnv("JWT_REFRESH_SECRET", ""),
		JWTExpiryMinutes:  15,
		RefreshExpiryDays: 7,

		EncryptionKey: mustGetEnv("ENCRYPTION_KEY"),

		MinIOEndpoint:   getEnv("MINIO_ENDPOINT", "localhost:9000"),
		MinIORootUser:   getEnv("MINIO_ROOT_USER", ""),
		MinIORootPass:   getEnv("MINIO_ROOT_PASSWORD", ""),
		MinIOBucketDocs: getEnv("MINIO_BUCKET_DOCS", "mastercap-documents"),

		TypesenseHost:   getEnv("TYPESENSE_HOST", "localhost"),
		TypesenseAPIKey: getEnv("TYPESENSE_API_KEY", ""),

		WhatsAppToken:         getEnv("WHATSAPP_TOKEN", ""),
		WhatsAppPhoneNumberID: getEnv("WHATSAPP_PHONE_NUMBER_ID", ""),
		WhatsAppVerifyToken:   getEnv("WHATSAPP_VERIFY_TOKEN", ""),

		GePGServiceID: getEnv("GEPG_SERVICE_ID", ""),
		GePGSPCode:    getEnv("GEPG_SP_CODE", ""),
		GePGAPIURL:    getEnv("GEPG_API_URL", "https://gepg.go.tz/api"),

		BOTExchangeRateURL: getEnv("BOT_EXCHANGE_RATE_URL", ""),

		SMTPHost:     getEnv("SMTP_HOST", ""),
		SMTPPort:     smtpPort,
		SMTPUser:     getEnv("SMTP_USER", ""),
		SMTPPassword: getEnv("SMTP_PASSWORD", ""),
		SMTPFrom:     getEnv("SMTP_FROM", ""),
	}

	if cfg.JWTRefreshSecret == "" {
		cfg.JWTRefreshSecret = cfg.JWTSecret + "-refresh"
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func mustGetEnv(key string) string {
	val := os.Getenv(key)
	if val == "" {
		panic(fmt.Sprintf("required environment variable %s is not set", key))
	}
	return val
}
