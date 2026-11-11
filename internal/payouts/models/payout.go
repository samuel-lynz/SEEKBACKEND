package models

import (
	"errors"
	"time"
)

type Payout struct {
	ID                   string    `bson:"_id" json:"id"`
	BeneficiaryID        string    `bson:"beneficiary_id" json:"beneficiary_id"`
	ReservedAmountMinor  int64     `bson:"reserved_amount_minor" json:"reserved_amount_minor"`
	DestinationReference string    `bson:"destination_reference" json:"destination_reference"`
	ProviderTransferRef  string    `bson:"provider_transfer_ref,omitempty" json:"provider_transfer_ref,omitempty"`
	Status               string    `bson:"status" json:"status"` // requested, reserved, processing, paid, failed/unknown
	CreatedAt            time.Time `bson:"created_at" json:"created_at"`
}

var (
	ErrInsufficientBalance = errors.New("insufficient available balance for payout reservation")
	ErrPayoutUnavailable   = errors.New("payout balance reservation is not implemented")
)
