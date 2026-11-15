package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/samuel-lynz/SEEKBACKEND/configs"
	authservices "github.com/samuel-lynz/SEEKBACKEND/internal/auth/services"
	database "github.com/samuel-lynz/SEEKBACKEND/internal/db"
	"github.com/samuel-lynz/SEEKBACKEND/internal/notifications"
	notificationservices "github.com/samuel-lynz/SEEKBACKEND/internal/notifications/services"
	"github.com/samuel-lynz/SEEKBACKEND/internal/payments/providers"
	"github.com/samuel-lynz/SEEKBACKEND/internal/router"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	appConfig, err := configs.LoadConfig()
	if err != nil {
		slog.Error("failed to load configuration", "error", err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(appConfig.MongoDBURI))
	if err != nil {
		slog.Error("failed to connect to mongo", "error", err)
		return
	}
	defer client.Disconnect(context.Background())

	db := client.Database(appConfig.DBName)

	// Ensure database-level unique index constraints
	if err := database.EnsureCriticalIndexes(ctx, db); err != nil {
		slog.Error("failed to ensure critical indexes", "error", err)
		return
	}

	tokenService, err := authservices.NewTokenService(
		appConfig.JWTSecret,
		appConfig.JWTIssuer,
		appConfig.JWTAccessTokenTTL,
	)
	if err != nil {
		slog.Error("failed to configure authentication", "error", err)
		return
	}

	paystack := providers.NewPaystackProvider(appConfig.PaystackSecretKey)
	notificationService := notifications.NewNotificationService(
		appConfig.SMTPHost,
		appConfig.SMTPPort,
		appConfig.SMTPSenderEmail,
		appConfig.SMTPSenderPassword,
	)
	notificationBroker := notificationservices.NewClientBroker()

	r := router.NewRouter(router.RouterConfig{
		DB:                  db,
		TokenService:        tokenService,
		PaystackProvider:    paystack,
		NotificationService: notificationService,
		NotificationBroker:  notificationBroker,
		AttributionSecret:   os.Getenv("ATTRIBUTION_SECRET"),
		PaystackSecretKey:   appConfig.PaystackSecretKey,
		PaymentCallbackURL:  appConfig.PaystackCallbackURL,
		CloudflareAccountID: appConfig.CloudflareAccountID,
		R2AccessKeyID:       appConfig.R2AccessKeyID,
		R2SecretAccessKey:   appConfig.R2SecretAccessKey,
		R2BucketName:        appConfig.R2BucketName,
		R2PublicBaseURL:     appConfig.R2PublicBaseURL,
	})

	slog.Info("starting HTTP server", "port", appConfig.Port)
	if err := http.ListenAndServe(":"+appConfig.Port, r); err != nil {
		slog.Error("server terminated", "error", err)
	}
}
