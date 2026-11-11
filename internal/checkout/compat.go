package checkout

import (
	"net/http"

	"github.com/samuel-lynz/SEEKBACKEND/internal/checkout/handlers"
	"github.com/samuel-lynz/SEEKBACKEND/internal/checkout/repositories"
	"github.com/samuel-lynz/SEEKBACKEND/internal/checkout/services"
	"go.mongodb.org/mongo-driver/mongo"
)

func HandleCheckoutQuote(db *mongo.Database) http.HandlerFunc {
	repo := repositories.NewCheckoutRepository(db)
	handler := handlers.NewCheckoutHandler(services.NewCheckoutService(repo))
	return handler.HandleCheckoutQuote()
}
