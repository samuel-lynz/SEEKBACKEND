package services

import (
	"context"
	"errors"
	"time"

	"github.com/samuel-lynz/SEEKBACKEND/internal/analytics/repositories"
)

type AnalyticsService struct {
	repo *repositories.AnalyticsRepository
}

func NewAnalyticsService(repo *repositories.AnalyticsRepository) *AnalyticsService {
	return &AnalyticsService{repo: repo}
}

func (s *AnalyticsService) GetVendorAnalyticsSummary(ctx context.Context, ownerUserID string) (map[string]any, error, int) {
	vendorID, err := s.repo.FindVendorIDByOwner(ctx, ownerUserID)
	if err != nil {
		return nil, errors.New("vendor profile not found"), 403
	}

	results, err := s.repo.AggregateVendorOrders(ctx, vendorID)
	if err != nil {
		return nil, errors.New("failed to calculate analytics summary"), 500
	}

	summary := map[string]any{
		"total_orders":      0,
		"gross_sales_minor": 0,
		"fulfilled_count":   0,
		"currency":          "GHS",
	}

	if len(results) > 0 {
		summary["total_orders"] = results[0]["total_orders"]
		summary["gross_sales_minor"] = results[0]["gross_sales_minor"]
		summary["fulfilled_count"] = results[0]["fulfilled_count"]
	}

	return summary, nil, 200
}

func (s *AnalyticsService) GetAdminOverviewAnalytics(ctx context.Context) (map[string]any, error) {
	totalUsers, err := s.repo.CountTotalUsers(ctx)
	if err != nil {
		return nil, err
	}

	globalResults, err := s.repo.AggregateGlobalPlatformMetrics(ctx)
	if err != nil {
		return nil, err
	}

	globalGMV := int64(0)
	totalOrders := int64(0)
	if len(globalResults) > 0 {
		if gmv, ok := globalResults[0]["global_gmv_minor"].(int64); ok {
			globalGMV = gmv
		}
		if ords, ok := globalResults[0]["total_orders"].(int64); ok {
			totalOrders = ords
		}
	}

	return map[string]any{
		"total_users":      totalUsers,
		"total_orders":     totalOrders,
		"global_gmv_minor": globalGMV,
		"currency":         "GHS",
		"timestamp":        time.Now(),
	}, nil
}
