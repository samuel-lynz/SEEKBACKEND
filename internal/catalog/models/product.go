package models

import (
	"errors"
	"time"
)

type AffiliateSettings struct {
	Enabled            bool   `bson:"enabled" json:"enabled"`
	Mode               string `bson:"mode" json:"mode"` // "open" or "approval_required"
	CommissionType     string `bson:"commission_type" json:"commission_type"`
	CommissionValueBps int64  `bson:"commission_value_bps" json:"commission_value_bps"` // basis points (e.g., 1000 = 10%)
	RuleVersion        int    `bson:"rule_version" json:"rule_version"`
}

type FulfilmentPolicy struct {
	Mode string `bson:"mode" json:"mode"` // e.g., "vendor_managed"
}

type InventoryPolicy struct {
	Tracked   bool `bson:"tracked" json:"tracked"`
	Available int  `bson:"available" json:"available"`
}

type Product struct {
	ID          string            `bson:"id" json:"id"`
	VendorID    string            `bson:"vendor_id" json:"vendor_id"`
	Name        string            `bson:"name" json:"name"`
	Description string            `bson:"description,omitempty" json:"description,omitempty"`
	Category    string            `bson:"category,omitempty" json:"category,omitempty"`
	Status      string            `bson:"status" json:"status"`           // "active", "draft", "archived"
	PriceMinor  int64             `bson:"price_minor" json:"price_minor"` // Integer minor units
	Currency    string            `bson:"currency" json:"currency"`
	Inventory   InventoryPolicy   `bson:"inventory" json:"inventory"`
	Affiliate   AffiliateSettings `bson:"affiliate" json:"affiliate"`
	Fulfilment  FulfilmentPolicy  `bson:"fulfilment" json:"fulfilment"`
	CreatedAt   time.Time         `bson:"created_at" json:"created_at"`
}

// Validate ensures basic rules are met before persistence
func (p *Product) Validate() error {
	if p.VendorID == "" {
		return errors.New("product must belong to a vendor")
	}
	if p.PriceMinor < 0 {
		return errors.New("price cannot be negative")
	}
	if p.Affiliate.Enabled {
		if p.Affiliate.CommissionType != "percentage" || p.Affiliate.CommissionValueBps <= 0 || p.Affiliate.CommissionValueBps > 10000 {
			return errors.New("enabled affiliate commissions require percentage basis points between 1 and 10000")
		}
		if p.Affiliate.Mode != "open" && p.Affiliate.Mode != "approval_required" {
			return errors.New("affiliate mode must be open or approval_required")
		}
	}
	if p.Status != "active" && p.Status != "draft" && p.Status != "archived" {
		return errors.New("invalid product status")
	}
	return nil
}
