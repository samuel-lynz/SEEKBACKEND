package repositories

import (
	"context"
	"time"

	"github.com/samuel-lynz/SEEKBACKEND/internal/workers/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type OutboxRepository struct {
	db *mongo.Database
}

func NewOutboxRepository(db *mongo.Database) *OutboxRepository {
	return &OutboxRepository{db: db}
}

// ClaimNextPendingJob atomically claims a pending outbox job by setting its status to "processing".
func (r *OutboxRepository) ClaimNextPendingJob(ctx context.Context) (models.OutboxJob, error) {
	collection := r.db.Collection("outbox_jobs")
	filter := bson.M{"status": "pending"}
	update := bson.M{
		"$set": bson.M{
			"status":     "processing",
			"updated_at": time.Now(),
		},
		"$inc": bson.M{"retry_count": 1},
	}
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)

	var job models.OutboxJob
	err := collection.FindOneAndUpdate(ctx, filter, update, opts).Decode(&job)
	return job, err
}

func (r *OutboxRepository) UpdateJobStatus(ctx context.Context, jobID string, status string, errorMessage string) error {
	collection := r.db.Collection("outbox_jobs")
	update := bson.M{
		"status":     status,
		"updated_at": time.Now(),
	}
	if errorMessage != "" {
		update["error_message"] = errorMessage
	} else {
		update["error_message"] = nil
	}

	_, err := collection.UpdateOne(ctx, bson.M{"_id": jobID}, bson.M{"$set": update})
	return err
}
