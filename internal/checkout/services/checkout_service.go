package services

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/samuel-lynz/SEEKBACKEND/internal/checkout/models"
	"github.com/samuel-lynz/SEEKBACKEND/internal/checkout/repositories"
	ledgersvc "github.com/samuel-lynz/SEEKBACKEND/internal/ledger/services"
	"go.mongodb.org/mongo-driver/mongo"
)

const flatShippingFeeMinor int64 = 1500

var (
	ErrInvalidCart           = errors.New("invalid cart")
	ErrProductUnavailable    = errors.New("product unavailable")
	ErrInsufficientInventory = errors.New("insufficient inventory")
	ErrUnsupportedCurrency   = errors.New("unsupported product currency")
	ErrInvalidProductPrice   = errors.New("invalid product price")
	ErrQuoteTotalOverflow    = errors.New("checkout total overflow")
)

type CheckoutService struct {
	repo *repositories.CheckoutRepository
}

func NewCheckoutService(repo *repositories.CheckoutRepository) *CheckoutService {
	return &CheckoutService{repo: repo}
}

// CalculateQuote reloads product data and derives checkout totals from trusted server-side prices.
func (s *CheckoutService) CalculateQuote(ctx context.Context, items []models.CartItem) (models.Quote, error) {
	if len(items) == 0 || len(items) > 100 {
		return models.Quote{}, ErrInvalidCart
	}
	quantities := make(map[string]int, len(items))
	productIDs := make([]string, 0, len(items))
	for _, item := range items {
		productID := strings.TrimSpace(item.ProductID)
		if productID == "" || len(productID) > 128 || item.Quantity < 1 || item.Quantity > 1000 {
			return models.Quote{}, ErrInvalidCart
		}
		if quantities[productID] == 0 {
			productIDs = append(productIDs, productID)
		}
		if quantities[productID] > 1000-item.Quantity {
			return models.Quote{}, ErrInvalidCart
		}
		quantities[productID] += item.Quantity
	}

	quote := models.Quote{
		Items:         make([]models.QuotedItem, 0, len(productIDs)),
		ShippingMinor: flatShippingFeeMinor,
		Currency:      "GHS",
	}
	for _, productID := range productIDs {
		product, err := s.repo.FindActiveProductByID(ctx, productID)
		if errors.Is(err, mongo.ErrNoDocuments) {
			return models.Quote{}, fmt.Errorf("%w: %s", ErrProductUnavailable, productID)
		}
		if err != nil {
			return models.Quote{}, fmt.Errorf("load product %q: %w", productID, err)
		}
		if product.Currency != "GHS" {
			return models.Quote{}, fmt.Errorf("%w: %s", ErrUnsupportedCurrency, productID)
		}
		quantity := quantities[productID]
		if product.Inventory.Tracked && product.Inventory.Available < quantity {
			return models.Quote{}, fmt.Errorf("%w: %s", ErrInsufficientInventory, productID)
		}
		if product.PriceMinor < 0 {
			return models.Quote{}, fmt.Errorf("%w: %s", ErrInvalidProductPrice, productID)
		}
		if product.PriceMinor > math.MaxInt64/int64(quantity) {
			return models.Quote{}, ErrQuoteTotalOverflow
		}
		lineTotal := product.PriceMinor * int64(quantity)
		platformFee, err := ledgersvc.PlatformFeeMinor(lineTotal)
		if err != nil {
			return models.Quote{}, err
		}
		if quote.SubtotalMinor > math.MaxInt64-lineTotal {
			return models.Quote{}, ErrQuoteTotalOverflow
		}
		quote.Items = append(quote.Items, models.QuotedItem{
			ProductID:                   productID,
			VendorID:                    product.VendorID,
			Name:                        product.Name,
			Quantity:                    quantity,
			UnitPriceMinor:              product.PriceMinor,
			LineTotalMinor:              lineTotal,
			PlatformFeeMinor:            platformFee,
			InventoryTracked:            product.Inventory.Tracked,
			AffiliateEnabled:            product.Affiliate.Enabled,
			AffiliateCommissionType:     product.Affiliate.CommissionType,
			AffiliateCommissionValueBps: product.Affiliate.CommissionValueBps,
		})
		quote.SubtotalMinor += lineTotal
	}
	if quote.SubtotalMinor > math.MaxInt64-quote.ShippingMinor {
		return models.Quote{}, ErrQuoteTotalOverflow
	}
	quote.TotalMinor = quote.SubtotalMinor + quote.ShippingMinor + quote.TaxMinor
	return quote, nil
}
