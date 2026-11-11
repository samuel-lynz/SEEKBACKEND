package models

import (
	"time"
)

// Vendor represents a store owner on the platform.
type Vendor struct {
	ID                     string    `bson:"_id" json:"id"`
	OwnerUserID            string    `bson:"owner_user_id" json:"owner_user_id"`
	DisplayName            string    `bson:"display_name" json:"display_name"`
	VerificationStatus     string    `bson:"verification_status" json:"verification_status"` // pending, verified, rejected
	ProtectedSettlementRef string    `bson:"protected_settlement_ref" json:"-"`              // protected reference
	CreatedAt              time.Time `bson:"created_at" json:"created_at"`
}

type VendorApplicationRequest struct {
	DisplayName            string `json:"display_name"`
	ProtectedSettlementRef string `json:"protected_settlement_ref"`
}
