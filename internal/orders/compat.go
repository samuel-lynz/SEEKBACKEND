package orders

import (
	"net/http"

	"github.com/samuel-lynz/SEEKBACKEND/internal/orders/handlers"
	"github.com/samuel-lynz/SEEKBACKEND/internal/orders/models"
	"github.com/samuel-lynz/SEEKBACKEND/internal/orders/repositories"
	"github.com/samuel-lynz/SEEKBACKEND/internal/orders/services"
	"go.mongodb.org/mongo-driver/mongo"
)

type Order = models.Order
type OrderItem = models.OrderItem
type VendorOrder = models.VendorOrder

func newHandler(db *mongo.Database) *handlers.OrderHandler {
	repo := repositories.NewOrderRepository(db)
	return handlers.NewOrderHandler(services.NewOrderService(repo, db))
}

func HandleCreateOrder(db *mongo.Database, attributionSecret string) http.HandlerFunc {
	return newHandler(db).HandleCreateOrder(attributionSecret)
}

func HandleGetOrder(db *mongo.Database) http.HandlerFunc {
	return newHandler(db).HandleGetOrder()
}

func HandleCancelOrder(db *mongo.Database) http.HandlerFunc {
	return newHandler(db).HandleCancelOrder()
}

func HandleGetVendorOrders(db *mongo.Database) http.HandlerFunc {
	return newHandler(db).HandleGetVendorOrders()
}

func HandleVendorFulfilment(db *mongo.Database) http.HandlerFunc {
	return newHandler(db).HandleVendorFulfilment()
}
