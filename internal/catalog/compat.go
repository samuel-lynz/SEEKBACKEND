package catalog

import (
	"net/http"

	"github.com/samuel-lynz/SEEKBACKEND/internal/catalog/handlers"
	"github.com/samuel-lynz/SEEKBACKEND/internal/catalog/models"
	"github.com/samuel-lynz/SEEKBACKEND/internal/catalog/repositories"
	"github.com/samuel-lynz/SEEKBACKEND/internal/catalog/services"
	"go.mongodb.org/mongo-driver/mongo"
)

type Product = models.Product

func HandleCreateProduct(db *mongo.Database) http.HandlerFunc {
	repo := repositories.NewCatalogRepository(db)
	handler := handlers.NewCatalogHandler(services.NewCatalogService(repo))
	return handler.HandleCreateProduct()
}
