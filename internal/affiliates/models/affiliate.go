package models

import (
	"time"
)

// AffiliateProduct links an affiliate user to a product promotion.
type AffiliateProduct struct {
	ID              string    `bson:"_id" json:"id"`
	UserID          string    `bson:"user_id" json:"user_id"`
	ProductID       string    `bson:"product_id" json:"product_id"`
	VendorID        string    `bson:"vendor_id" json:"vendor_id"`
	PromotionStatus string    `bson:"promotion_status" json:"promotion_status"` // e.g., "pending", "active", "revoked"
	ReferralCode    string    `bson:"referral_code" json:"referral_code"`       // Unique referral code
	CreatedAt       time.Time `bson:"created_at" json:"created_at"`
	ApprovedAt      time.Time `bson:"approved_at,omitempty" json:"approved_at,omitempty"`
}

// Attribution records a visitor's click through an affiliate link.
type Attribution struct {
	ID                string    `bson:"_id" json:"id"`
	PromotionID       string    `bson:"promotion_id" json:"promotion_id"`
	AffiliateUserID   string    `bson:"affiliate_user_id" json:"affiliate_user_id"`
	ProductID         string    `bson:"product_id" json:"product_id"`
	ClickTime         time.Time `bson:"click_time" json:"click_time"`
	Expiry            time.Time `bson:"expiry" json:"expiry"`                         // Configurable attribution window
	OpaqueVisitorID   string    `bson:"opaque_visitor_id" json:"opaque_visitor_id"`   // Privacy-conscious visitor identifier
	EligibilityStatus string    `bson:"eligibility_status" json:"eligibility_status"` // "valid", "ineligible", "expired"
}
