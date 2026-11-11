package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/samuel-lynz/SEEKBACKEND/internal/catalog/models"
	"github.com/samuel-lynz/SEEKBACKEND/internal/catalog/repositories"
)

var (
	ErrInsufficientStock          = errors.New("insufficient tracked inventory available")
	ErrInvalidReservationQuantity = errors.New("reservation quantity must be positive")
)

type CatalogService struct {
	repo *repositories.CatalogRepository
}

func NewCatalogService(repo *repositories.CatalogRepository) *CatalogService {
	return &CatalogService{repo: repo}
}

func (s *CatalogService) GetMyVendorStore(ctx context.Context, ownerUserID string) (map[string]any, error) {
	return s.repo.FindVendorStoreByOwnerID(ctx, ownerUserID)
}

func (s *CatalogService) CreateProduct(ctx context.Context, ownerUserID string, product models.Product) (models.Product, error) {
	vendorID, err := s.repo.FindVendorByOwnerID(ctx, ownerUserID)
	if err != nil {
		return models.Product{}, errors.New("vendor profile not found")
	}

	product.ID = "product_" + time.Now().Format("20060102150405")
	product.Status = "draft"
	product.CreatedAt = time.Now()
	product.VendorID = vendorID

	if err := product.Validate(); err != nil {
		return models.Product{}, err
	}

	if err := s.repo.InsertProduct(ctx, product); err != nil {
		return models.Product{}, errors.New("failed to save product")
	}

	return product, nil
}

func (s *CatalogService) UpdateProduct(ctx context.Context, ownerUserID string, productID string, updates map[string]any) error {
	vendorID, err := s.repo.FindVendorByOwnerID(ctx, ownerUserID)
	if err != nil {
		return errors.New("vendor profile not found")
	}

	matchedCount, err := s.repo.UpdateProductFields(ctx, productID, vendorID, updates)
	if err != nil || matchedCount == 0 {
		return errors.New("product not found or unauthorized")
	}

	return nil
}

func (s *CatalogService) PublishProduct(ctx context.Context, productID string) error {
	return s.repo.UpdateProductStatus(ctx, productID, "active")
}

func (s *CatalogService) BrowseActiveProducts(ctx context.Context) ([]models.Product, error) {
	return s.repo.FindActiveProducts(ctx)
}

func (s *CatalogService) ReserveStock(ctx context.Context, productID string, quantity int) error {
	if quantity <= 0 {
		return ErrInvalidReservationQuantity
	}

	modifiedCount, err := s.repo.ReserveStockAtomically(ctx, productID, quantity)
	if err != nil {
		return fmt.Errorf("failed to reserve stock: %w", err)
	}

	if modifiedCount == 0 {
		return ErrInsufficientStock
	}

	return nil
}
