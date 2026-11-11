package database

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// EnsureCriticalIndexes creates unique index constraints to prevent race conditions and idempotency violations.
func EnsureCriticalIndexes(ctx context.Context, db *mongo.Database) error {
	// 1. Orders idempotency per customer (Prevents duplicate order submissions under concurrent requests)
	_, err := db.Collection("orders").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{
			{Key: "customer_id", Value: 1},
			{Key: "idempotency_key", Value: 1},
		},
		Options: options.Index().SetUnique(true).SetName("customer_id_idempotency_unique"),
	})
	if err != nil {
		return fmt.Errorf("failed to create orders idempotency index: %w", err)
	}

	// 2. Payment attempts idempotency (Prevents double payment initializations for the same order attempt)
	_, err = db.Collection("payment_attempts").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{
			{Key: "order_id", Value: 1},
			{Key: "idempotency_key", Value: 1},
		},
		Options: options.Index().SetUnique(true).SetName("order_payment_attempt_unique"),
	})
	if err != nil {
		return fmt.Errorf("failed to create payment attempts index: %w", err)
	}

	// 3. Webhook event deduplication (Ensures provider webhooks are never processed more than once)
	_, err = db.Collection("payment_events").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{
			{Key: "provider", Value: 1},
			{Key: "provider_event_id", Value: 1},
		},
		Options: options.Index().SetUnique(true).SetName("provider_event_unique"),
	})
	if err != nil {
		return fmt.Errorf("failed to create payment events webhook index: %w", err)
	}

	return nil
}
