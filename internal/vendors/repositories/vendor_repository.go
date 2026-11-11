package repositories

import (
	"context"

	"github.com/samuel-lynz/SEEKBACKEND/internal/catalog/models"
	vendorModels "github.com/samuel-lynz/SEEKBACKEND/internal/vendors/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type VendorRepository struct {
	db *mongo.Database
}

func NewVendorRepository(db *mongo.Database) *VendorRepository {
	return &VendorRepository{db: db}
}

func (r *VendorRepository) FindOrderByIDAndCustomer(ctx context.Context, orderID string, customerID string) (map[string]any, error) {
	var order map[string]any
	err := r.db.Collection("orders").FindOne(ctx, bson.M{"_id": orderID, "customer_id": customerID}).Decode(&order)
	return order, err
}

func (r *VendorRepository) CancelOrderState(ctx context.Context, orderID string) (int64, error) {
	result, err := r.db.Collection("orders").UpdateOne(
		ctx,
		bson.M{"_id": orderID, "order_state": "pending"},
		bson.M{"$set": bson.M{"order_state": "cancelled"}},
	)
	if err != nil {
		return 0, err
	}
	return result.ModifiedCount, nil
}

func (r *VendorRepository) FindVendorByOwnerID(ctx context.Context, ownerUserID string) (vendorModels.Vendor, error) {
	var vendor vendorModels.Vendor
	err := r.db.Collection("vendors").FindOne(ctx, bson.M{"owner_user_id": ownerUserID}).Decode(&vendor)
	return vendor, err
}

func (r *VendorRepository) FindVendorOrdersByVendor(ctx context.Context, vendorID string) ([]map[string]any, error) {
	cursor, err := r.db.Collection("vendor_orders").Find(ctx, bson.M{"vendor_id": vendorID})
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

func (r *VendorRepository) UpdateVendorOrderFulfilment(ctx context.Context, vendorOrderID string, fulfilmentStatus string) error {
	_, err := r.db.Collection("vendor_orders").UpdateOne(
		ctx,
		bson.M{"_id": vendorOrderID},
		bson.M{"$set": bson.M{"fulfilment_status": fulfilmentStatus}},
	)
	return err
}

func (r *VendorRepository) InsertVendor(ctx context.Context, vendor vendorModels.Vendor) error {
	_, err := r.db.Collection("vendors").InsertOne(ctx, vendor)
	return err
}

func (r *VendorRepository) FindVendorMapByOwnerID(ctx context.Context, ownerUserID string) (map[string]any, error) {
	var vendor map[string]any
	err := r.db.Collection("vendors").FindOne(ctx, bson.M{"owner_user_id": ownerUserID}).Decode(&vendor)
	return vendor, err
}

func (r *VendorRepository) UpdateVendorProduct(ctx context.Context, productID string, vendorID string, updates map[string]any) (int64, error) {
	result, err := r.db.Collection("products").UpdateOne(
		ctx,
		bson.M{"id": productID, "vendor_id": vendorID},
		bson.M{"$set": updates},
	)
	if err != nil {
		return 0, err
	}
	return result.MatchedCount, nil
}

func (r *VendorRepository) PublishDraftProduct(ctx context.Context, productID string, vendorID string) (int64, error) {
	result, err := r.db.Collection("products").UpdateOne(
		ctx,
		bson.M{"id": productID, "vendor_id": vendorID, "status": "draft"},
		bson.M{"$set": bson.M{"status": "active"}},
	)
	if err != nil {
		return 0, err
	}
	return result.MatchedCount, nil
}

func (r *VendorRepository) FindActiveProducts(ctx context.Context) ([]models.Product, error) {
	cursor, err := r.db.Collection("products").Find(ctx, bson.M{"status": "active"})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var products []models.Product
	if err := cursor.All(ctx, &products); err != nil {
		return nil, err
	}
	return products, nil
}
