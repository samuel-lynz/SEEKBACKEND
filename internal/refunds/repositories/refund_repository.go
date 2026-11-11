// internal/refunds/repositories/refund_repository.go
package repositories

import (
	"context"

	ordermodels "github.com/samuel-lynz/SEEKBACKEND/internal/orders/models"
	"github.com/samuel-lynz/SEEKBACKEND/internal/refunds/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type RefundRepository struct {
	db *mongo.Database
}

func NewRefundRepository(db *mongo.Database) *RefundRepository {
	return &RefundRepository{db: db}
}

// Accept ctx which will be sessionCtx inside transactions
func (r *RefundRepository) FindOrderByIDAndCustomer(ctx context.Context, sessionCtx mongo.SessionContext, orderID string, customerID string) (ordermodels.Order, error) {
	var order ordermodels.Order
	err := r.db.Collection("orders").FindOne(sessionCtx, bson.M{
		"_id":         orderID,
		"customer_id": customerID,
	}).Decode(&order)
	return order, err
}

func (r *RefundRepository) FindPreviousRefunds(ctx context.Context, sessionCtx mongo.SessionContext, orderID string) ([]models.Refund, error) {
	refundCursor, err := r.db.Collection("refunds").Find(sessionCtx, bson.M{
		"order_id": orderID,
		"status":   bson.M{"$in": bson.A{"pending", "approved", "completed"}},
	})
	if err != nil {
		return nil, err
	}
	defer refundCursor.Close(sessionCtx)

	var previousRefunds []models.Refund
	if err := refundCursor.All(sessionCtx, &previousRefunds); err != nil {
		return nil, err
	}
	return previousRefunds, nil
}

func (r *RefundRepository) IncrementRefundsRequested(ctx context.Context, sessionCtx mongo.SessionContext, orderID string, customerID string, requestedAmount int64) (int64, error) {
	result, err := r.db.Collection("orders").UpdateOne(sessionCtx, bson.M{
		"_id":           orderID,
		"customer_id":   customerID,
		"payment_state": "paid",
	}, bson.M{"$inc": bson.M{"refunds_requested_minor": requestedAmount}})
	if err != nil {
		return 0, err
	}
	return result.MatchedCount, nil
}

func (r *RefundRepository) InsertRefund(ctx context.Context, sessionCtx mongo.SessionContext, refund models.Refund) error {
	_, err := r.db.Collection("refunds").InsertOne(sessionCtx, refund)
	return err
}

func (r *RefundRepository) Client() *mongo.Client {
	return r.db.Client()
}
