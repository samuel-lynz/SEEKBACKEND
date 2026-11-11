package payments

import (
	"net/http"

	"github.com/samuel-lynz/SEEKBACKEND/internal/notifications"
	"github.com/samuel-lynz/SEEKBACKEND/internal/payments/handlers"
	"github.com/samuel-lynz/SEEKBACKEND/internal/payments/providers"
	"github.com/samuel-lynz/SEEKBACKEND/internal/payments/repositories"
	"github.com/samuel-lynz/SEEKBACKEND/internal/payments/services"
	"go.mongodb.org/mongo-driver/mongo"
)

func newHandler(db *mongo.Database) *handlers.PaymentHandler {
	repo := repositories.NewPaymentRepository(db)
	return handlers.NewPaymentHandler(services.NewPaymentService(repo, db))
}

func HandleInitializePayment(db *mongo.Database, paystack *providers.PaystackProvider, notificationService *notifications.NotificationService, callbackURL string) http.HandlerFunc {
	return newHandler(db).HandleInitializePayment(paystack, notificationService, callbackURL)
}

func HandleProviderWebhook(db *mongo.Database, paystackSecret string) http.HandlerFunc {
	return newHandler(db).HandleProviderWebhook(paystackSecret)
}
