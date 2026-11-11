package configs

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                string
	MongoDBURI          string
	DBName              string
	JWTSecret           string
	JWTIssuer           string
	JWTAccessTokenTTL   time.Duration
	PaystackSecretKey   string
	PaystackCallbackURL string
	SMTPHost            string
	SMTPPort            string
	SMTPSenderEmail     string
	SMTPSenderPassword  string
	CORSAllowedOrigins  []string
	CloudflareAccountID string
	R2AccessKeyID       string
	R2SecretAccessKey   string
	R2BucketName        string
	R2PublicBaseURL     string
}

func LoadConfig() (*Config, error) {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("load .env: %w", err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mongoURI := os.Getenv("MONGODB_URI")
	if mongoURI == "" {
		mongoURI = "mongodb://localhost:27017/?replicaSet=rs0" // Replica-set setup for transaction testing
	}

	dbName := os.Getenv("DB_NAME")
	if dbName == "" {
		dbName = "seek_db"
	}

	jwtIssuer := os.Getenv("JWT_ISSUER")
	if jwtIssuer == "" {
		jwtIssuer = "seek-backend"
	}

	jwtTTL := 15 * time.Minute
	if value := os.Getenv("JWT_ACCESS_TOKEN_TTL"); value != "" {
		parsedTTL, err := time.ParseDuration(value)
		if err != nil {
			return nil, fmt.Errorf("parse JWT_ACCESS_TOKEN_TTL: %w", err)
		}
		jwtTTL = parsedTTL
	}

	var corsAllowedOrigins []string
	for _, origin := range strings.Split(os.Getenv("CORS_ALLOWED_ORIGINS"), ",") {
		if origin = strings.TrimSpace(origin); origin != "" {
			corsAllowedOrigins = append(corsAllowedOrigins, origin)
		}
	}

	return &Config{
		Port:                port,
		MongoDBURI:          mongoURI,
		DBName:              dbName,
		JWTSecret:           os.Getenv("JWT_SECRET"),
		JWTIssuer:           jwtIssuer,
		JWTAccessTokenTTL:   jwtTTL,
		PaystackSecretKey:   os.Getenv("PAYSTACK_SECRET_KEY"),
		PaystackCallbackURL: os.Getenv("PAYSTACK_CALLBACK_URL"),
		SMTPHost:            os.Getenv("SMTP_HOST"),
		SMTPPort:            os.Getenv("SMTP_PORT"),
		SMTPSenderEmail:     os.Getenv("SMTP_SENDER_EMAIL"),
		SMTPSenderPassword:  os.Getenv("SMTP_SENDER_PASSWORD"),
		CORSAllowedOrigins:  corsAllowedOrigins,
		CloudflareAccountID: os.Getenv("CLOUDFLARE_ACCOUNT_ID"),
		R2AccessKeyID:       os.Getenv("R2_ACCESS_KEY_ID"),
		R2SecretAccessKey:   os.Getenv("R2_SECRET_ACCESS_KEY"),
		R2BucketName:        os.Getenv("R2_BUCKET_NAME"),
		R2PublicBaseURL:     os.Getenv("R2_PUBLIC_BASE_URL"),
	}, nil
}
