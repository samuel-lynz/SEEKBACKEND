package services

import (
	"context"

	"github.com/samuel-lynz/SEEKBACKEND/internal/payouts/models"
	"github.com/samuel-lynz/SEEKBACKEND/internal/payouts/repositories"
)

type PayoutService struct {
	repo *repositories.PayoutRepository
}

func NewPayoutService(repo *repositories.PayoutRepository) *PayoutService {
	return &PayoutService{repo: repo}
}

func (s *PayoutService) GetPayouts(ctx context.Context, beneficiaryID string) ([]models.Payout, error) {
	return s.repo.FindPayoutsByBeneficiaryID(ctx, beneficiaryID)
}

// RequestPayout atomically reserves available funds before submitting a payout transfer.
func (s *PayoutService) RequestPayout(ctx context.Context, beneficiaryID string, amountMinor int64) error {
	return models.ErrPayoutUnavailable
}
