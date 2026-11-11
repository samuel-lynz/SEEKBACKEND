package analytics

import (
	"net/http"

	"github.com/samuel-lynz/SEEKBACKEND/internal/analytics/handlers"
	"github.com/samuel-lynz/SEEKBACKEND/internal/analytics/repositories"
	"github.com/samuel-lynz/SEEKBACKEND/internal/analytics/services"
	"go.mongodb.org/mongo-driver/mongo"
)

func newHandler(db *mongo.Database) *handlers.AnalyticsHandler {
	return handlers.NewAnalyticsHandler(services.NewAnalyticsService(repositories.NewAnalyticsRepository(db)))
}

func HandleVendorAnalyticsSummary(db *mongo.Database) http.HandlerFunc {
	return newHandler(db).HandleVendorAnalyticsSummary()
}

func HandleAdminOverviewAnalytics(db *mongo.Database) http.HandlerFunc {
	return newHandler(db).HandleAdminOverviewAnalytics()
}
