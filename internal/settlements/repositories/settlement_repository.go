package repositories

import (
	"context"

	"github.com/samuel-lynz/SEEKBACKEND/internal/settlements/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type SettlementRepository struct {
	db *mongo.Database
}

func NewSettlementRepository(db *mongo.Database) *SettlementRepository {
	return &SettlementRepository{db: db}
}

func (r *SettlementRepository) FindVendorIDByOwnerID(ctx context.Context, ownerUserID string) (string, error) {
	var vendor struct {
		ID string `bson:"_id"`
	}
	err := r.db.Collection("vendors").FindOne(ctx, bson.M{"owner_user_id": ownerUserID}).Decode(&vendor)
	return vendor.ID, err
}

func (r *SettlementRepository) FindSettlementsByVendorID(ctx context.Context, vendorID string) ([]models.Settlement, error) {
	cursor, err := r.db.Collection("settlements").Find(ctx, bson.M{"vendor_id": vendorID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	settlementList := make([]models.Settlement, 0)
	if err := cursor.All(ctx, &settlementList); err != nil {
		return nil, err
	}
	return settlementList, nil
}
