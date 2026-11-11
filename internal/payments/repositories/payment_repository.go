package repositories

import (
	"context"
	"time"

	ledgermodels "github.com/samuel-lynz/SEEKBACKEND/internal/ledger/models"
	ordermodels "github.com/samuel-lynz/SEEKBACKEND/internal/orders/models"
	paymentmodels "github.com/samuel-lynz/SEEKBACKEND/internal/payments/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type PaymentRepository struct {
	db *mongo.Database
}

func NewPaymentRepository(db *mongo.Database) *PaymentRepository {
	return &PaymentRepository{db: db}
}

func (r *PaymentRepository) FindUserEmailByID(ctx context.Context, userID string) (string, error) {
	var user struct {
		Email string `bson:"email"`
	}
	err := r.db.Collection("users").FindOne(ctx, bson.M{"_id": userID}).Decode(&user)
	return user.Email, err
}

func (r *PaymentRepository) FindPendingOrderByID(ctx context.Context, orderID string, customerID string) (ordermodels.Order, error) {
	var order ordermodels.Order
	err := r.db.Collection("orders").FindOne(ctx, bson.M{
		"_id":           orderID,
		"customer_id":   customerID,
		"payment_state": "pending",
	}).Decode(&order)
	return order, err
}

func (r *PaymentRepository) FindPaymentAttemptByIdempotency(ctx context.Context, orderID string, idempotencyKey string) (paymentmodels.PaymentAttempt, error) {
	var attempt paymentmodels.PaymentAttempt
	err := r.db.Collection("payment_attempts").FindOne(ctx, bson.M{
		"order_id":        orderID,
		"idempotency_key": idempotencyKey,
	}).Decode(&attempt)
	return attempt, err
}

func (r *PaymentRepository) InsertPaymentAttempt(ctx context.Context, attempt map[string]any) error {
	_, err := r.db.Collection("payment_attempts").InsertOne(ctx, attempt)
	return err
}

func (r *PaymentRepository) FindPaymentAttemptByReference(ctx context.Context, sessionCtx mongo.SessionContext, reference string, provider string) (struct {
	OrderID     string `bson:"order_id"`
	AmountMinor int64  `bson:"amount_minor"`
	Currency    string `bson:"currency"`
}, error) {
	var attempt struct {
		OrderID     string `bson:"order_id"`
		AmountMinor int64  `bson:"amount_minor"`
		Currency    string `bson:"currency"`
	}
	err := r.db.Collection("payment_attempts").FindOne(sessionCtx, bson.M{
		"reference": reference,
		"provider":  provider,
	}).Decode(&attempt)
	return attempt, err
}

func (r *PaymentRepository) FindLedgerAllocationForCapture(ctx context.Context, sessionCtx mongo.SessionContext, orderID string, reference string) (ledgermodels.OrderAllocation, error) {
	var allocation ledgermodels.OrderAllocation
	err := r.db.Collection("ledger_allocations").FindOne(sessionCtx, bson.M{
		"_id":               orderID,
		"payment_reference": reference,
		"status":            "pending_payment",
	}).Decode(&allocation)
	return allocation, err
}

func (r *PaymentRepository) FindOrderForWebhookCapture(ctx context.Context, sessionCtx mongo.SessionContext, orderID string, amountMinor int64, currency string) (ordermodels.Order, error) {
	var order ordermodels.Order
	err := r.db.Collection("orders").FindOne(sessionCtx, bson.M{
		"_id":                orderID,
		"total_amount_minor": amountMinor,
		"currency":           currency,
		"payment_state":      "pending",
		"order_state":        "pending",
	}).Decode(&order)
	return order, err
}

func (r *PaymentRepository) InsertPaymentEvent(ctx context.Context, sessionCtx mongo.SessionContext, event map[string]any) error {
	_, err := r.db.Collection("payment_events").InsertOne(sessionCtx, event)
	return err
}

func (r *PaymentRepository) UpdatePaymentEventStatus(ctx context.Context, sessionCtx mongo.SessionContext, eventID string, status string) error {
	_, err := r.db.Collection("payment_events").UpdateOne(sessionCtx,
		bson.M{"_id": eventID}, bson.M{"$set": bson.M{"processing_status": status}},
	)
	return err
}

func (r *PaymentRepository) InsertAffiliateCommissions(ctx context.Context, sessionCtx mongo.SessionContext, records []any) error {
	if len(records) == 0 {
		return nil
	}
	_, err := r.db.Collection("affiliate_commissions").InsertMany(sessionCtx, records)
	return err
}

func (r *PaymentRepository) CaptureOrderAndAttempt(ctx context.Context, sessionCtx mongo.SessionContext, orderID string, reference string, amountMinor int64, currency string, now time.Time) error {
	orderResult, err := r.db.Collection("orders").UpdateOne(sessionCtx, bson.M{
		"_id":                orderID,
		"total_amount_minor": amountMinor,
		"currency":           currency,
		"payment_state":      "pending",
		"order_state":        "pending",
	}, bson.M{"$set": bson.M{
		"payment_state": "paid",
		"order_state":   "confirmed",
		"paid_at":       now,
	}})
	if err != nil {
		return err
	}
	if orderResult.MatchedCount != 1 {
		return mongo.ErrNoDocuments
	}

	if _, err := r.db.Collection("vendor_orders").UpdateMany(sessionCtx,
		bson.M{"parent_order_id": orderID, "payment_state": "pending"},
		bson.M{"$set": bson.M{"payment_state": "paid"}},
	); err != nil {
		return err
	}

	attemptResult, err := r.db.Collection("payment_attempts").UpdateOne(sessionCtx, bson.M{
		"reference": reference,
		"state":     "initialized",
	}, bson.M{"$set": bson.M{"state": "succeeded", "updated_at": now}})
	if err != nil {
		return err
	}
	if attemptResult.MatchedCount != 1 {
		return mongo.ErrNoDocuments
	}

	allocationResult, err := r.db.Collection("ledger_allocations").UpdateOne(sessionCtx, bson.M{
		"_id":               orderID,
		"payment_reference": reference,
		"status":            "pending_payment",
	}, bson.M{"$set": bson.M{"status": "captured", "updated_at": now, "captured_at": now}})
	if err != nil {
		return err
	}
	if allocationResult.MatchedCount != 1 {
		return mongo.ErrNoDocuments
	}

	return nil
}

func (r *PaymentRepository) Client() *mongo.Client {
	return r.db.Client()
}
