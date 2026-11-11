package repositories

import (
	"context"

	"github.com/samuel-lynz/SEEKBACKEND/internal/payouts/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type PayoutRepository struct {
	db *mongo.Database
}

func NewPayoutRepository(db *mongo.Database) *PayoutRepository {
	return &PayoutRepository{db: db}
}

func (r *PayoutRepository) FindPayoutsByBeneficiaryID(ctx context.Context, beneficiaryID string) ([]models.Payout, error) {
	cursor, err := r.db.Collection("payouts").Find(ctx, bson.M{"beneficiary_id": beneficiaryID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var payouts []models.Payout
	if err := cursor.All(ctx, &payouts); err != nil {
		return nil, err
	}
	return payouts, nil
}
