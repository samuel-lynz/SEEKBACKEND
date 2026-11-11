package repositories

import (
	"context"
	"time"

	"github.com/samuel-lynz/SEEKBACKEND/internal/orders/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type OrderRepository struct {
	db *mongo.Database
}

func NewOrderRepository(db *mongo.Database) *OrderRepository {
	return &OrderRepository{db: db}
}

func (r *OrderRepository) FindOrderByIDAndCustomer(ctx context.Context, orderID string, customerID string) (map[string]any, error) {
	var order map[string]any
	err := r.db.Collection("orders").FindOne(ctx, bson.M{"_id": orderID, "customer_id": customerID}).Decode(&order)
	return order, err
}

func (r *OrderRepository) FindVendorByOwnerID(ctx context.Context, ownerUserID string) (string, error) {
	var vendor struct {
		ID string `bson:"_id"`
	}
	err := r.db.Collection("vendors").FindOne(ctx, bson.M{"owner_user_id": ownerUserID}).Decode(&vendor)
	return vendor.ID, err
}

func (r *OrderRepository) FindVendorOrdersByVendor(ctx context.Context, vendorID string) ([]map[string]any, error) {
	cursor, err := r.db.Collection("vendor_orders").Find(ctx, bson.M{"vendor_id": vendorID, "payment_state": "paid"})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var vendorOrders []map[string]any
	if err := cursor.All(ctx, &vendorOrders); err != nil {
		return nil, err
	}
	return vendorOrders, nil
}

func (r *OrderRepository) FindExistingOrderByIdempotency(ctx context.Context, customerID string, idempotencyKey string) (models.Order, error) {
	var existing models.Order
	err := r.db.Collection("orders").FindOne(ctx, bson.M{
		"customer_id":     customerID,
		"idempotency_key": idempotencyKey,
	}).Decode(&existing)
	return existing, err
}

func (r *OrderRepository) InsertOrder(ctx context.Context, order models.Order) error {
	_, err := r.db.Collection("orders").InsertOne(ctx, order)
	return err
}

func (r *OrderRepository) InsertVendorOrder(ctx context.Context, vendorOrder *models.VendorOrder) error {
	_, err := r.db.Collection("vendor_orders").InsertOne(ctx, vendorOrder)
	return err
}

func (r *OrderRepository) FindAndUpdateOrderCancellation(ctx context.Context, sessionCtx mongo.SessionContext, orderID string, customerID string) (models.Order, error) {
	var order models.Order
	err := r.db.Collection("orders").FindOneAndUpdate(
		sessionCtx,
		bson.M{"_id": orderID, "customer_id": customerID, "order_state": "pending"},
		bson.M{"$set": bson.M{"order_state": "cancelled"}},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&order)
	return order, err
}

func (r *OrderRepository) IncrementProductInventory(ctx context.Context, sessionCtx mongo.SessionContext, productID string, quantity int) (int64, error) {
	result, err := r.db.Collection("products").UpdateOne(
		sessionCtx,
		bson.M{"id": productID},
		bson.M{"$inc": bson.M{"inventory.available": quantity}},
	)
	if err != nil {
		return 0, err
	}
	return result.MatchedCount, nil
}

func (r *OrderRepository) CancelVendorOrders(ctx context.Context, sessionCtx mongo.SessionContext, parentOrderID string) error {
	_, err := r.db.Collection("vendor_orders").UpdateMany(sessionCtx,
		bson.M{"parent_order_id": parentOrderID, "payment_state": "pending"},
		bson.M{"$set": bson.M{"payment_state": "cancelled", "fulfilment_status": "cancelled"}},
	)
	return err
}

func (r *OrderRepository) FindVendorOrderForFulfilment(ctx context.Context, sessionCtx mongo.SessionContext, vendorOrderID string, vendorID string) (models.VendorOrder, error) {
	var vendorOrder models.VendorOrder
	err := r.db.Collection("vendor_orders").FindOne(sessionCtx, bson.M{
		"_id": vendorOrderID, "vendor_id": vendorID, "payment_state": "paid",
	}).Decode(&vendorOrder)
	return vendorOrder, err
}

func (r *OrderRepository) UpdateFulfilmentStatus(ctx context.Context, sessionCtx mongo.SessionContext, vendorOrderID string, vendorID string, currentStatus string, nextStatus string, updatedAt time.Time) (int64, error) {
	result, err := r.db.Collection("vendor_orders").UpdateOne(sessionCtx,
		bson.M{"_id": vendorOrderID, "vendor_id": vendorID, "payment_state": "paid", "fulfilment_status": currentStatus},
		bson.M{"$set": bson.M{"fulfilment_status": nextStatus, "updated_at": updatedAt}},
	)
	if err != nil {
		return 0, err
	}
	return result.MatchedCount, nil
}

func (r *OrderRepository) UpdateAffiliateCommissionsAvailable(ctx context.Context, sessionCtx mongo.SessionContext, vendorOrderID string, availableAt time.Time) (int64, error) {
	result, err := r.db.Collection("affiliate_commissions").UpdateMany(sessionCtx,
		bson.M{"vendor_order_id": vendorOrderID, "status": "pending"},
		bson.M{"$set": bson.M{"status": "available", "available_at": availableAt}},
	)
	if err != nil {
		return 0, err
	}
	return result.ModifiedCount, nil
}

func (r *OrderRepository) FindActivePromotionByProductAndID(ctx context.Context, sessionCtx mongo.SessionContext, promotionID string, productID string) (struct {
	UserID    string `bson:"user_id"`
	ProductID string `bson:"product_id"`
}, error) {
	var promotion struct {
		UserID    string `bson:"user_id"`
		ProductID string `bson:"product_id"`
	}
	err := r.db.Collection("affiliate_products").FindOne(sessionCtx, bson.M{
		"_id": promotionID, "promotion_status": "active", "product_id": productID,
	}).Decode(&promotion)
	return promotion, err
}

func (r *OrderRepository) Client() *mongo.Client {
	return r.db.Client()
}
