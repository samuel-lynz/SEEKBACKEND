package models

import (
	"time"
)

type OutboxJob struct {
	ID           string    `bson:"_id" json:"id"`
	JobType      string    `bson:"job_type" json:"job_type"`
	PayloadRef   string    `bson:"payload_ref" json:"payload_ref"`
	Status       string    `bson:"status" json:"status"` // pending, processing, completed, failed
	RetryCount   int       `bson:"retry_count" json:"retry_count"`
	MaxRetries   int       `bson:"max_retries" json:"max_retries"`
	ErrorMessage string    `bson:"error_message,omitempty" json:"error_message,omitempty"`
	CreatedAt    time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt    time.Time `bson:"updated_at" json:"updated_at"`
}
