package repositories

import (
	"context"

	"github.com/samuel-lynz/SEEKBACKEND/internal/media/models"
	"go.mongodb.org/mongo-driver/mongo"
)

type MediaRepository struct {
	db *mongo.Database
}

func NewMediaRepository(db *mongo.Database) *MediaRepository {
	return &MediaRepository{db: db}
}

func (r *MediaRepository) InsertAssetRecord(ctx context.Context, asset models.AssetRecord) error {
	collection := r.db.Collection("media_assets")
	_, err := collection.InsertOne(ctx, asset)
	return err
}
