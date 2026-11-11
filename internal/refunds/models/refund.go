package models

import (
	"errors"
	"time"
)

// Refund represents an item-level or order-level refund request and status.
type Refund struct {
	ID                string    `bson:"_id" json:"id"`
	OrderID           string    `bson:"order_id" json:"order_id"`
	ItemID            string    `bson:"item_id,omitempty" json:"item_id,omitempty"`
	RequestedAmount   int64     `bson:"requested_amount" json:"requested_amount"` // Integer minor units
	Currency          string    `bson:"currency" json:"currency"`
	Reason            string    `bson:"reason" json:"reason"`
	ProviderReference string    `bson:"provider_reference" json:"provider_reference"`
	Status            string    `bson:"status" json:"status"` // e.g., "pending", "approved", "completed", "failed"
	CreatedAt         time.Time `bson:"created_at" json:"created_at"`
}

type RefundRequest struct {
	ItemID          string `json:"item_id"`
	RequestedAmount int64  `json:"requested_amount"` // Integer minor units
	Reason          string `json:"reason"`
}

var (
	ErrRefundOrderNotPaid   = errors.New("refund order is not paid")
	ErrRefundItemNotFound   = errors.New("refund item not found")
	ErrRefundAmountExceeded = errors.New("refund amount exceeds refundable balance")
)
