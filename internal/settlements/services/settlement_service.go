package services

import (
	"context"
	"errors"

	"github.com/samuel-lynz/SEEKBACKEND/internal/settlements/models"
	"github.com/samuel-lynz/SEEKBACKEND/internal/settlements/repositories"
)

type SettlementService struct {
	repo *repositories.SettlementRepository
}

func NewSettlementService(repo *repositories.SettlementRepository) *SettlementService {
	return &SettlementService{repo: repo}
}

func (s *SettlementService) GetVendorSettlements(ctx context.Context, ownerUserID string) ([]models.Settlement, error) {
	vendorID, err := s.repo.FindVendorIDByOwnerID(ctx, ownerUserID)
	if err != nil {
		return nil, errors.New("vendor profile not found")
	}

	return s.repo.FindSettlementsByVendorID(ctx, vendorID)
}
