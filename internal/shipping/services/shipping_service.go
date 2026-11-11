package services

import (
	"context"
	"errors"
	"math"
	"strings"

	"github.com/samuel-lynz/SEEKBACKEND/internal/shipping/models"
	"github.com/samuel-lynz/SEEKBACKEND/internal/shipping/repositories"
)

const (
	perKgRateMinor = int64(500)
	maxWeightKg    = 500.0
)

var (
	ErrUnsupportedRegion = errors.New("region is not supported")
	ErrInvalidCity       = errors.New("city is required and must be at most 100 characters")
	ErrInvalidWeight     = errors.New("total_weight must be greater than 0 and no more than 500 kilograms")
)

type ShippingService struct {
	repo *repositories.ShippingRepository
}

func NewShippingService(repo *repositories.ShippingRepository) *ShippingService {
	return &ShippingService{repo: repo}
}

func (s *ShippingService) CalculateShipping(ctx context.Context, req models.ShippingCalcRequest) (models.ShippingCalcResponse, error) {
	req.Region = strings.TrimSpace(req.Region)
	req.City = strings.TrimSpace(req.City)

	if req.City == "" || len(req.City) > 100 {
		return models.ShippingCalcResponse{}, ErrInvalidCity
	}
	if math.IsNaN(req.TotalWeight) || math.IsInf(req.TotalWeight, 0) || req.TotalWeight <= 0 || req.TotalWeight > maxWeightKg {
		return models.ShippingCalcResponse{}, ErrInvalidWeight
	}

	zone, err := s.repo.FindShippingZoneByRegion(ctx, req.Region)
	if err != nil {
		return models.ShippingCalcResponse{}, ErrUnsupportedRegion
	}

	extraKg := math.Ceil(math.Max(0, req.TotalWeight-1))
	calculatedFeeMinor := zone.BaseRateMinor + int64(extraKg)*perKgRateMinor

	return models.ShippingCalcResponse{
		Region:            req.Region,
		City:              req.City,
		ShippingFeeMinor:  calculatedFeeMinor,
		Currency:          "GHS",
		EstimatedDelivery: zone.Delivery,
	}, nil
}
