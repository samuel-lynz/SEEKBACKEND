package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/samuel-lynz/SEEKBACKEND/internal/catalog/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

var (
	ErrInsufficientStock          = errors.New("insufficient tracked inventory available")
	ErrInvalidReservationQuantity = errors.New("reservation quantity must be positive")
)

// ReserveStock decrements tracked inventory for a product by quantity against the
// given database. It returns ErrInvalidReservationQuantity for non-positive
// quantities and ErrInsufficientStock when there is not enough tracked inventory.
func ReserveStock(ctx context.Context, db *mongo.Database, productID string, quantity int) error {
	if quantity <= 0 {
		return ErrInvalidReservationQuantity
	}
	repo := &CatalogRepository{db: db}
	modifiedCount, err := repo.ReserveStockAtomically(ctx, productID, quantity)
	if err != nil {
		return fmt.Errorf("failed to reserve stock: %w", err)
	}
	if modifiedCount == 0 {
		return ErrInsufficientStock
	}
	return nil
}

type CatalogRepository struct {
	db *mongo.Database
}

func NewCatalogRepository(db *mongo.Database) *CatalogRepository {
	return &CatalogRepository{db: db}
}

func (r *CatalogRepository) FindVendorByOwnerID(ctx context.Context, ownerUserID string) (string, error) {
	var vendor struct {
		ID string `bson:"_id"`
	}
	err := r.db.Collection("vendors").FindOne(ctx, bson.M{"owner_user_id": ownerUserID}).Decode(&vendor)
	return vendor.ID, err
}

func (r *CatalogRepository) FindVendorStoreByOwnerID(ctx context.Context, ownerUserID string) (map[string]any, error) {
	var vendor map[string]any
	err := r.db.Collection("vendors").FindOne(ctx, bson.M{"owner_user_id": ownerUserID}).Decode(&vendor)
	return vendor, err
}

func (r *CatalogRepository) InsertProduct(ctx context.Context, product models.Product) error {
	_, err := r.db.Collection("products").InsertOne(ctx, product)
	return err
}

func (r *CatalogRepository) UpdateProductFields(ctx context.Context, productID string, vendorID string, updates map[string]any) (int64, error) {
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

func (r *CatalogRepository) UpdateProductStatus(ctx context.Context, productID string, status string) error {
	_, err := r.db.Collection("products").UpdateOne(
		ctx,
		bson.M{"id": productID},
		bson.M{"$set": bson.M{"status": status}},
	)
	return err
}

func (r *CatalogRepository) FindActiveProducts(ctx context.Context) ([]models.Product, error) {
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

func (r *CatalogRepository) ReserveStockAtomically(ctx context.Context, productID string, quantity int) (int64, error) {
	filter := bson.M{
		"id":                  productID,
		"inventory.tracked":   true,
		"inventory.available": bson.M{"$gte": quantity},
	}
	update := bson.M{
		"$inc": bson.M{"inventory.available": -quantity},
	}

	result, err := r.db.Collection("products").UpdateOne(ctx, filter, update)
	if err != nil {
		return 0, err
	}
	return result.ModifiedCount, nil
}
