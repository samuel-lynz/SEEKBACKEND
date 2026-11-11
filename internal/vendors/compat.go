package vendors

import (
	"net/http"

	"github.com/samuel-lynz/SEEKBACKEND/internal/vendors/handlers"
	"github.com/samuel-lynz/SEEKBACKEND/internal/vendors/repositories"
	"github.com/samuel-lynz/SEEKBACKEND/internal/vendors/services"
	"go.mongodb.org/mongo-driver/mongo"
)

func newHandler(db *mongo.Database) *handlers.VendorHandler {
	repo := repositories.NewVendorRepository(db)
	return handlers.NewVendorHandler(services.NewVendorService(repo))
}

func HandlePublishProduct(db *mongo.Database) http.HandlerFunc {
	return newHandler(db).HandlePublishProduct()
}

func HandleBrowseProducts(db *mongo.Database) http.HandlerFunc {
	return newHandler(db).HandleBrowseProducts()
}
