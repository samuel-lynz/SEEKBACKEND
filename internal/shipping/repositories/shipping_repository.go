package repositories

import (
	"context"

	"github.com/samuel-lynz/SEEKBACKEND/internal/shipping/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type ShippingRepository struct {
	db *mongo.Database
}

func NewShippingRepository(db *mongo.Database) *ShippingRepository {
	return &ShippingRepository{db: db}
}

func (r *ShippingRepository) FindShippingZoneByRegion(ctx context.Context, region string) (models.ShippingZone, error) {
	var zone models.ShippingZone
	err := r.db.Collection("shipping_zones").FindOne(ctx, bson.M{"_id": region}).Decode(&zone)
	if err != nil {
		// Fallback check if region is stored as a field rather than _id
		err = r.db.Collection("shipping_zones").FindOne(ctx, bson.M{"region": region}).Decode(&zone)
	}
	return zone, err
}
