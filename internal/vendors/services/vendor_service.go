package services

import (
	"context"
	"errors"
	"time"

	"github.com/samuel-lynz/SEEKBACKEND/internal/catalog/models"
	vendorModels "github.com/samuel-lynz/SEEKBACKEND/internal/vendors/models"
	"github.com/samuel-lynz/SEEKBACKEND/internal/vendors/repositories"
)

var (
	ErrOrderCannotBeCancelled = errors.New("order cannot be cancelled")
	ErrVendorProfileNotFound  = errors.New("vendor profile not found")
	ErrProductNotFound        = errors.New("product not found or unauthorized")
	ErrDraftProductNotFound   = errors.New("draft product not found")
)

type VendorService struct {
	repo *repositories.VendorRepository
}

func NewVendorService(repo *repositories.VendorRepository) *VendorService {
	return &VendorService{repo: repo}
}

func (s *VendorService) GetCustomerOrder(ctx context.Context, orderID string, customerID string) (map[string]any, error) {
	return s.repo.FindOrderByIDAndCustomer(ctx, orderID, customerID)
}

func (s *VendorService) CancelOrder(ctx context.Context, orderID string) error {
	modifiedCount, err := s.repo.CancelOrderState(ctx, orderID)
	if err != nil || modifiedCount == 0 {
		return ErrOrderCannotBeCancelled
	}
	return nil
}

func (s *VendorService) GetVendorOrders(ctx context.Context, ownerUserID string) ([]map[string]any, error) {
	vendor, err := s.repo.FindVendorByOwnerID(ctx, ownerUserID)
	if err != nil {
		return nil, ErrVendorProfileNotFound
	}
	return s.repo.FindVendorOrdersByVendor(ctx, vendor.ID)
}

func (s *VendorService) UpdateVendorFulfilment(ctx context.Context, vendorOrderID string, fulfilmentStatus string) error {
	return s.repo.UpdateVendorOrderFulfilment(ctx, vendorOrderID, fulfilmentStatus)
}

func (s *VendorService) CreateVendor(ctx context.Context, ownerUserID string, req vendorModels.VendorApplicationRequest) (vendorModels.Vendor, error) {
	vendor := vendorModels.Vendor{
		ID:                     "vendor_" + ownerUserID,
		OwnerUserID:            ownerUserID,
		DisplayName:            req.DisplayName,
		VerificationStatus:     "pending",
		ProtectedSettlementRef: req.ProtectedSettlementRef,
		CreatedAt:              time.Now(),
	}

	err := s.repo.InsertVendor(ctx, vendor)
	if err != nil {
		return vendorModels.Vendor{}, err
	}
	return vendor, nil
}

func (s *VendorService) GetMyVendor(ctx context.Context, ownerUserID string) (map[string]any, error) {
	vendor, err := s.repo.FindVendorMapByOwnerID(ctx, ownerUserID)
	if err != nil {
		return nil, ErrVendorProfileNotFound
	}
	return vendor, nil
}

func (s *VendorService) UpdateVendorProduct(ctx context.Context, ownerUserID string, productID string, updates map[string]any) error {
	vendor, err := s.repo.FindVendorByOwnerID(ctx, ownerUserID)
	if err != nil {
		return ErrVendorProfileNotFound
	}

	matchedCount, err := s.repo.UpdateVendorProduct(ctx, productID, vendor.ID, updates)
	if err != nil || matchedCount == 0 {
		return ErrProductNotFound
	}
	return nil
}

func (s *VendorService) PublishProduct(ctx context.Context, ownerUserID string, productID string) error {
	vendor, err := s.repo.FindVendorByOwnerID(ctx, ownerUserID)
	if err != nil {
		return ErrVendorProfileNotFound
	}

	matchedCount, err := s.repo.PublishDraftProduct(ctx, productID, vendor.ID)
	if err != nil {
		return err
	}
	if matchedCount != 1 {
		return ErrDraftProductNotFound
	}
	return nil
}

func (s *VendorService) BrowseActiveProducts(ctx context.Context) ([]models.Product, error) {
	return s.repo.FindActiveProducts(ctx)
}
