package models

import (
	"time"
)

// Settlement represents a vendor statement summarizing gross sales, fees, reserves, and net payable.
type Settlement struct {
	ID                string    `bson:"_id" json:"id"`
	VendorID          string    `bson:"vendor_id" json:"vendor_id"`
	CoveredOrders     []string  `bson:"covered_orders" json:"covered_orders"`
	GrossSalesMinor   int64     `bson:"gross_sales_minor" json:"gross_sales_minor"`
	FeesMinor         int64     `bson:"fees_minor" json:"fees_minor"`
	RefundsMinor      int64     `bson:"refunds_minor" json:"refunds_minor"`
	ReservesMinor     int64     `bson:"reserves_minor" json:"reserves_minor"`
	NetPayableMinor   int64     `bson:"net_payable_minor" json:"net_payable_minor"`
	ProviderReference string    `bson:"provider_reference" json:"provider_reference"`
	Status            string    `bson:"status" json:"status"`
	CreatedAt         time.Time `bson:"created_at" json:"created_at"`
}
