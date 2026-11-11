package refunds

import (
	"net/http"

	"github.com/samuel-lynz/SEEKBACKEND/internal/refunds/handlers"
	"github.com/samuel-lynz/SEEKBACKEND/internal/refunds/repositories"
	"github.com/samuel-lynz/SEEKBACKEND/internal/refunds/services"
	"go.mongodb.org/mongo-driver/mongo"
)

func HandleRequestRefund(db *mongo.Database) http.HandlerFunc {
	repo := repositories.NewRefundRepository(db)
	handler := handlers.NewRefundHandler(services.NewRefundService(repo))
	return handler.HandleRequestRefund()
}
