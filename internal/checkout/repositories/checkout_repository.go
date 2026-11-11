package repositories

import (
	"context"

	"github.com/samuel-lynz/SEEKBACKEND/internal/catalog/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type CheckoutRepository struct {
	db *mongo.Database
}

func NewCheckoutRepository(db *mongo.Database) *CheckoutRepository {
	return &CheckoutRepository{db: db}
}

func (r *CheckoutRepository) FindActiveProductByID(ctx context.Context, productID string) (models.Product, error) {
	var product models.Product
	err := r.db.Collection("products").FindOne(ctx, bson.M{
		"id":     productID,
		"status": "active",
	}).Decode(&product)
	return product, err
}
