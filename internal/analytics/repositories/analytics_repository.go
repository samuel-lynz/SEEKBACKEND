package repositories

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type AnalyticsRepository struct {
	db *mongo.Database
}

func NewAnalyticsRepository(db *mongo.Database) *AnalyticsRepository {
	return &AnalyticsRepository{db: db}
}

func (r *AnalyticsRepository) FindVendorIDByOwner(ctx context.Context, ownerUserID string) (string, error) {
	var vendor struct {
		ID string `bson:"_id"`
	}
	err := r.db.Collection("vendors").FindOne(ctx, bson.M{"owner_user_id": ownerUserID}).Decode(&vendor)
	return vendor.ID, err
}

func (r *AnalyticsRepository) AggregateVendorOrders(ctx context.Context, vendorID string) ([]bson.M, error) {
	collection := r.db.Collection("vendor_orders")
	pipeline := mongo.Pipeline{
		bson.D{{Key: "$match", Value: bson.M{"vendor_id": vendorID, "payment_state": "paid"}}},
		bson.D{{Key: "$group", Value: bson.M{
			"_id":               nil,
			"total_orders":      bson.M{"$sum": 1},
			"gross_sales_minor": bson.M{"$sum": "$subtotal_minor"},
			"fulfilled_count": bson.M{
				"$sum": bson.M{
					"$cond": bson.A{bson.M{"$eq": []any{"$fulfilment_status", "fulfilled"}}, 1, 0},
				},
			},
		}}},
	}

	cursor, err := collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []bson.M
	if err := cursor.All(ctx, &results); err != nil {
		return nil, err
	}
	return results, nil
}

func (r *AnalyticsRepository) CountTotalUsers(ctx context.Context) (int64, error) {
	return r.db.Collection("users").CountDocuments(ctx, bson.M{})
}

func (r *AnalyticsRepository) AggregateGlobalPlatformMetrics(ctx context.Context) ([]bson.M, error) {
	collection := r.db.Collection("orders")
	pipeline := mongo.Pipeline{
		bson.D{{Key: "$group", Value: bson.M{
			"_id": nil,
			"global_gmv_minor": bson.M{"$sum": bson.M{"$cond": bson.A{
				bson.M{"$eq": bson.A{"$payment_state", "paid"}},
				"$total_amount_minor",
				0,
			}}},
			"total_orders": bson.M{"$sum": 1},
		}}},
	}

	cursor, err := collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var globalResults []bson.M
	if err := cursor.All(ctx, &globalResults); err != nil {
		return nil, err
	}
	return globalResults, nil
}
