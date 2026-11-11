package models

import (
	"time"
)

type CartItemInput struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}

type CheckoutRequest struct {
	Items             []CartItemInput `json:"items"`
	ShippingAddressID string          `json:"shipping_address_id"`
	IdempotencyKey    string          `json:"idempotency_key"`
}

type CreateOrderRequest struct {
	Items             []CartItemInput `json:"items"`
	ShippingAddressID string          `json:"shipping_address_id"`
	IdempotencyKey    string          `json:"idempotency_key"`
}

// Order represents the parent customer order document.
type Order struct {
	ID                string      `bson:"_id" json:"id"`
	CustomerID        string      `bson:"customer_id" json:"customer_id"`
	IdempotencyKey    string      `bson:"idempotency_key" json:"-"`
	RequestHash       string      `bson:"request_hash" json:"-"`
	ShippingAddressID string      `bson:"shipping_address_id,omitempty" json:"shipping_address_id,omitempty"`
	Items             []OrderItem `bson:"items" json:"items"`
	Currency          string      `bson:"currency" json:"currency"`
	SubtotalMinor     int64       `bson:"subtotal_minor" json:"subtotal_minor"`
	ShippingMinor     int64       `bson:"shipping_minor" json:"shipping_minor"`
	TaxMinor          int64       `bson:"tax_minor" json:"tax_minor"`
	TotalAmountMinor  int64       `bson:"total_amount_minor" json:"total_amount_minor"`
	PaymentState      string      `bson:"payment_state" json:"payment_state"` // e.g., "pending", "paid"
	OrderState        string      `bson:"order_state" json:"order_state"`     // e.g., "pending", "confirmed", "cancelled"
	CreatedAt         time.Time   `bson:"created_at" json:"created_at"`
}

type OrderItem struct {
	ProductID                string `bson:"product_id" json:"product_id"`
	VendorID                 string `bson:"vendor_id" json:"vendor_id"`
	Name                     string `bson:"name" json:"name"`
	Quantity                 int    `bson:"quantity" json:"quantity"`
	UnitPriceMinor           int64  `bson:"unit_price_minor" json:"unit_price_minor"`
	LineTotalMinor           int64  `bson:"line_total_minor" json:"line_total_minor"`
	PlatformFeeMinor         int64  `bson:"platform_fee_minor" json:"-"`
	InventoryTracked         bool   `bson:"inventory_tracked" json:"-"`
	AffiliateUserID          string `bson:"affiliate_user_id,omitempty" json:"affiliate_user_id,omitempty"`
	AffiliateCommissionBps   int64  `bson:"affiliate_commission_bps,omitempty" json:"-"`
	AffiliateCommissionMinor int64  `bson:"affiliate_commission_minor,omitempty" json:"-"`
}

// VendorOrder represents vendor-specific suborders for fulfilment tracking.
type VendorOrder struct {
	ID               string      `bson:"_id" json:"id"`
	ParentOrderID    string      `bson:"parent_order_id" json:"parent_order_id"`
	VendorID         string      `bson:"vendor_id" json:"vendor_id"`
	PaymentState     string      `bson:"payment_state" json:"payment_state"`
	FulfilmentStatus string      `bson:"fulfilment_status" json:"fulfilment_status"` // e.g., "unfulfilled", "fulfilled"
	SubtotalMinor    int64       `bson:"subtotal_minor" json:"subtotal_minor"`
	Items            []OrderItem `bson:"items" json:"items"`
	CreatedAt        time.Time   `bson:"created_at" json:"created_at"`
}
