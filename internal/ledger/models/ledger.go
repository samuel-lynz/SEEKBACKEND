package models

import (
	"errors"
	"time"
)

var (
	ErrInvalidAllocation  = errors.New("order allocation is invalid")
	ErrAllocationConflict = errors.New("order already has a different allocation or payment reference")
	ErrUnbalancedEntries  = errors.New("ledger entries are not balanced")
	ErrInvalidEntry       = errors.New("ledger entry is invalid")
)

type AllocationInputLine struct {
	ProductID                string
	VendorID                 string
	Quantity                 int
	GrossMinor               int64
	PlatformFeeMinor         int64
	AffiliateUserID          string
	AffiliateCommissionBps   int64
	AffiliateCommissionMinor int64
}

type AllocationLine struct {
	ProductID                string `bson:"product_id" json:"product_id"`
	VendorID                 string `bson:"vendor_id" json:"vendor_id"`
	Quantity                 int    `bson:"quantity" json:"quantity"`
	GrossMinor               int64  `bson:"gross_minor" json:"gross_minor"`
	PlatformFeeBps           int64  `bson:"platform_fee_bps" json:"platform_fee_bps"`
	PlatformFeeMinor         int64  `bson:"platform_fee_minor" json:"platform_fee_minor"`
	AffiliateUserID          string `bson:"affiliate_user_id,omitempty" json:"affiliate_user_id,omitempty"`
	AffiliateCommissionBps   int64  `bson:"affiliate_commission_bps,omitempty" json:"affiliate_commission_bps,omitempty"`
	AffiliateCommissionMinor int64  `bson:"affiliate_commission_minor,omitempty" json:"affiliate_commission_minor,omitempty"`
	VendorPayableMinor       int64  `bson:"vendor_payable_minor" json:"vendor_payable_minor"`
}

type OrderAllocation struct {
	ID                       string                      `bson:"_id" json:"order_id"`
	PaymentReference         string                      `bson:"payment_reference" json:"payment_reference"`
	SnapshotHash             string                      `bson:"snapshot_hash" json:"snapshot_hash"`
	Status                   string                      `bson:"status" json:"status"`
	Currency                 string                      `bson:"currency" json:"currency"`
	ItemSubtotalMinor        int64                       `bson:"item_subtotal_minor" json:"item_subtotal_minor"`
	ShippingMinor            int64                       `bson:"shipping_minor" json:"shipping_minor"`
	TotalMinor               int64                       `bson:"total_minor" json:"total_minor"`
	PlatformFeeTotalMinor    int64                       `bson:"platform_fee_total_minor" json:"platform_fee_total_minor"`
	AffiliateCommissionTotal int64                       `bson:"affiliate_commission_total_minor" json:"affiliate_commission_total_minor"`
	VendorPayableTotalMinor  int64                       `bson:"vendor_payable_total_minor" json:"vendor_payable_total_minor"`
	Lines                    []AllocationLine            `bson:"lines" json:"lines"`
	VendorSubtotals          map[string]int64            `bson:"vendor_subtotals" json:"vendor_subtotals"`
	PlatformFeesByVendor     map[string]int64            `bson:"platform_fees_by_vendor" json:"platform_fees_by_vendor"`
	CommissionsByVendor      map[string]map[string]int64 `bson:"commissions_by_vendor" json:"commissions_by_vendor"`
	CreatedAt                time.Time                   `bson:"created_at" json:"created_at"`
	UpdatedAt                time.Time                   `bson:"updated_at" json:"updated_at"`
}

type AllocationSnapshot struct {
	OrderID          string           `json:"order_id"`
	PaymentReference string           `json:"payment_reference"`
	Currency         string           `json:"currency"`
	SubtotalMinor    int64            `json:"subtotal_minor"`
	ShippingMinor    int64            `json:"shipping_minor"`
	TotalMinor       int64            `json:"total_minor"`
	Lines            []AllocationLine `json:"lines"`
}

type LedgerTransaction struct {
	ID             string    `bson:"_id" json:"id"`
	Account        string    `bson:"account" json:"account"`
	Reference      string    `bson:"reference" json:"reference"`
	Amount         int64     `bson:"amount" json:"amount"`
	Currency       string    `bson:"currency" json:"currency"`
	Direction      string    `bson:"direction" json:"direction"`             // "debit" or "credit"
	IdempotencyKey string    `bson:"idempotency_key" json:"idempotency_key"` // Unique index constraint
	CreatedAt      time.Time `bson:"created_at" json:"created_at"`
}
