package repositories

import (
	"context"

	"github.com/samuel-lynz/SEEKBACKEND/internal/admin/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type AdminRepository struct {
	db *mongo.Database
}

func NewAdminRepository(db *mongo.Database) *AdminRepository {
	return &AdminRepository{db: db}
}

func (r *AdminRepository) InsertAuditLog(ctx context.Context, entry models.AuditLogEntry) error {
	collection := r.db.Collection("audit_logs")
	_, err := collection.InsertOne(ctx, entry)
	return err
}

func (r *AdminRepository) VerifyVendor(ctx context.Context, vendorID string) error {
	collection := r.db.Collection("vendors")
	_, err := collection.UpdateOne(
		ctx,
		bson.M{"_id": vendorID},
		bson.M{"$set": bson.M{"verification_status": "verified"}},
	)
	return err
}

func (r *AdminRepository) UpdateProductStatus(ctx context.Context, productID string, status string) error {
	collection := r.db.Collection("products")
	_, err := collection.UpdateOne(
		ctx,
		bson.M{"id": productID},
		bson.M{"$set": bson.M{"status": status}},
	)
	return err
}

func (r *AdminRepository) GetUnresolvedReconciliationExceptions(ctx context.Context) ([]map[string]any, error) {
	collection := r.db.Collection("reconciliation_exceptions")
	cursor, err := collection.Find(ctx, bson.M{"resolved": false})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var exceptions []map[string]any
	if err := cursor.All(ctx, &exceptions); err != nil {
		return nil, err
	}
	return exceptions, nil
}

func (r *AdminRepository) ResolveReconciliationException(ctx context.Context, exceptionID string, adminUserID string) error {
	collection := r.db.Collection("reconciliation_exceptions")
	_, err := collection.UpdateOne(
		ctx,
		bson.M{"_id": exceptionID},
		bson.M{"$set": bson.M{"resolved": true, "resolved_by": adminUserID}},
	)
	return err
}
