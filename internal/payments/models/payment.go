package models

import (
	"time"
)

type PaymentInitRequest struct {
	OrderID        string `json:"order_id"`
	Provider       string `json:"provider"`
	IdempotencyKey string `json:"idempotency_key"`
}

type PaystackWebhookPayload struct {
	Event string `json:"event"`
	Data  struct {
		Reference string `json:"reference"`
		Amount    int64  `json:"amount"`
		Currency  string `json:"currency"`
		Status    string `json:"status"`
	} `json:"data"`
}

type WebhookEvent struct {
	Provider         string `bson:"provider" json:"provider"`
	ProviderEventID  string `bson:"provider_event_id" json:"provider_event_id"`
	EventType        string `bson:"event_type" json:"event_type"`
	Payload          string `bson:"payload" json:"payload"`
	ProcessingStatus string `bson:"processing_status" json:"processing_status"` // e.g., "pending", "processed"
}

type PaymentAttempt struct {
	OrderID          string    `bson:"order_id"`
	Provider         string    `bson:"provider"`
	IdempotencyKey   string    `bson:"idempotency_key"`
	Reference        string    `bson:"reference"`
	AuthorizationURL string    `bson:"authorization_url"`
	AmountMinor      int64     `bson:"amount_minor"`
	Currency         string    `bson:"currency"`
	State            string    `bson:"state"`
	CreatedAt        time.Time `bson:"created_at"`
	UpdatedAt        time.Time `bson:"updated_at,omitempty"`
}
