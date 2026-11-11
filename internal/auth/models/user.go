package models

import (
	"time"
)

// User represents an account in the system. Never rely on role alone for resource access.
type User struct {
	ID           string    `bson:"_id" json:"id"`
	Email        string    `bson:"email" json:"email"`
	PasswordHash string    `bson:"password_hash" json:"-"`
	Status       string    `bson:"status" json:"status"`             // active, suspended, etc.
	Capabilities []string  `bson:"capabilities" json:"capabilities"` // e.g., "vendor:manage", "payout:request"
	CreatedAt    time.Time `bson:"created_at" json:"created_at"`
}

type AuthSession struct {
	ID        string    `bson:"_id" json:"id"`
	UserID    string    `bson:"user_id" json:"user_id"`
	TokenHash string    `bson:"token_hash" json:"-"`
	ExpiresAt time.Time `bson:"expires_at" json:"expires_at"`
	CreatedAt time.Time `bson:"created_at" json:"created_at"`
}

type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
