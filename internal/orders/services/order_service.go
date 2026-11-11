package services

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/samuel-lynz/SEEKBACKEND/internal/affiliates"
	catalogrepo "github.com/samuel-lynz/SEEKBACKEND/internal/catalog/repositories"
	checkoutmodels "github.com/samuel-lynz/SEEKBACKEND/internal/checkout/models"
	checkoutrepo "github.com/samuel-lynz/SEEKBACKEND/internal/checkout/repositories"
	checkoutsvc "github.com/samuel-lynz/SEEKBACKEND/internal/checkout/services"
	ledgerrepos "github.com/samuel-lynz/SEEKBACKEND/internal/ledger/repositories"
	ledgersvc "github.com/samuel-lynz/SEEKBACKEND/internal/ledger/services"
	"github.com/samuel-lynz/SEEKBACKEND/internal/orders/models"
	"github.com/samuel-lynz/SEEKBACKEND/internal/orders/repositories"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

var (
	ErrIdempotencyConflict         = errors.New("idempotency key reused for different order")
	ErrInvalidFulfilmentTransition = errors.New("invalid fulfilment transition")
	ErrVendorPayableInvalid        = errors.New("vendor payable is invalid")
)

type OrderService struct {
	repo *repositories.OrderRepository
	db   *mongo.Database
}

func NewOrderService(repo *repositories.OrderRepository, db *mongo.Database) *OrderService {
	return &OrderService{repo: repo, db: db}
}

func (s *OrderService) ProcessCheckoutQuote(ctx context.Context, req models.CheckoutRequest) (int64, error) {
	items := make([]checkoutmodels.CartItem, len(req.Items))
	for index, item := range req.Items {
		items[index] = checkoutmodels.CartItem{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
		}
	}
	quote, err := checkoutsvc.NewCheckoutService(checkoutrepo.NewCheckoutRepository(s.db)).CalculateQuote(ctx, items)
	if err != nil {
		return 0, err
	}
	return quote.TotalMinor, nil
}

func (s *OrderService) GetCustomerOrder(ctx context.Context, orderID string, customerID string) (map[string]any, error) {
	return s.repo.FindOrderByIDAndCustomer(ctx, orderID, customerID)
}

func (s *OrderService) CancelOrder(ctx context.Context, orderID string, customerID string) error {
	session, err := s.repo.Client().StartSession()
	if err != nil {
		return err
	}
	defer session.EndSession(ctx)

	_, err = session.WithTransaction(ctx, func(sessionCtx mongo.SessionContext) (any, error) {
		order, findErr := s.repo.FindAndUpdateOrderCancellation(ctx, sessionCtx, orderID, customerID)
		if findErr != nil {
			return nil, findErr
		}
		for _, item := range order.Items {
			if !item.InventoryTracked {
				continue
			}
			matchedCount, updateErr := s.repo.IncrementProductInventory(ctx, sessionCtx, item.ProductID, item.Quantity)
			if updateErr != nil {
				return nil, updateErr
			}
			if matchedCount != 1 {
				return nil, errors.New("order product no longer exists")
			}
		}
		if updateErr := s.repo.CancelVendorOrders(ctx, sessionCtx, orderID); updateErr != nil {
			return nil, updateErr
		}
		return nil, nil
	})

	return err
}

func (s *OrderService) GetVendorOrders(ctx context.Context, ownerUserID string) ([]map[string]any, error) {
	vendorID, err := s.repo.FindVendorByOwnerID(ctx, ownerUserID)
	if err != nil {
		return nil, err
	}
	return s.repo.FindVendorOrdersByVendor(ctx, vendorID)
}

func (s *OrderService) UpdateVendorFulfilment(ctx context.Context, ownerUserID string, vendorOrderID string, newStatus string) error {
	vendorID, err := s.repo.FindVendorByOwnerID(ctx, ownerUserID)
	if err != nil {
		return err
	}

	session, err := s.repo.Client().StartSession()
	if err != nil {
		return err
	}
	defer session.EndSession(ctx)

	_, err = session.WithTransaction(ctx, func(sessionCtx mongo.SessionContext) (any, error) {
		vendorOrder, err := s.repo.FindVendorOrderForFulfilment(ctx, sessionCtx, vendorOrderID, vendorID)
		if err != nil {
			return nil, err
		}
		if vendorOrder.FulfilmentStatus == newStatus {
			return nil, nil
		}
		if !validFulfilmentTransition(vendorOrder.FulfilmentStatus, newStatus) {
			return nil, ErrInvalidFulfilmentTransition
		}

		matchedCount, err := s.repo.UpdateFulfilmentStatus(ctx, sessionCtx, vendorOrderID, vendorID, vendorOrder.FulfilmentStatus, newStatus, time.Now().UTC())
		if err != nil || matchedCount != 1 {
			return nil, ErrInvalidFulfilmentTransition
		}

		if newStatus == "fulfilled" {
			affiliateAmounts := make(map[string]int64)
			var totalAffiliateCommission int64
			var totalPlatformFee int64
			for _, item := range vendorOrder.Items {
				totalPlatformFee += item.PlatformFeeMinor
				if item.AffiliateUserID != "" && item.AffiliateCommissionMinor > 0 {
					affiliateAmounts[item.AffiliateUserID] += item.AffiliateCommissionMinor
					totalAffiliateCommission += item.AffiliateCommissionMinor
				}
			}
			if totalPlatformFee+totalAffiliateCommission > vendorOrder.SubtotalMinor {
				return nil, ErrVendorPayableInvalid
			}
			vendorPayable := vendorOrder.SubtotalMinor - totalPlatformFee - totalAffiliateCommission
			if vendorPayable > 0 {
				ledgerSvc := ledgersvc.NewLedgerService(ledgerrepos.NewLedgerRepository(s.db))
				vendorEntries, err := ledgerSvc.BuildVendorReleaseEntries(vendorOrder.ID, vendorOrder.VendorID, "GHS", vendorPayable, time.Now())
				if err != nil {
					return nil, err
				}
				if err := ledgerSvc.InsertBalancedEntries(sessionCtx, vendorEntries); err != nil {
					return nil, err
				}
			}
			ledgerSvc := ledgersvc.NewLedgerService(ledgerrepos.NewLedgerRepository(s.db))
			for affiliateID, amount := range affiliateAmounts {
				entries, err := ledgerSvc.BuildAffiliateReleaseEntries(vendorOrder.ID, affiliateID, "GHS", amount, time.Now())
				if err != nil {
					return nil, err
				}
				if err := ledgerSvc.InsertBalancedEntries(sessionCtx, entries); err != nil {
					return nil, err
				}
			}
			if len(affiliateAmounts) > 0 {
				modifiedCount, err := s.repo.UpdateAffiliateCommissionsAvailable(ctx, sessionCtx, vendorOrder.ID, time.Now().UTC())
				if err != nil {
					return nil, err
				}
				if int(modifiedCount) != len(affiliateAmounts) {
					return nil, errors.New("affiliate commission records do not match fulfilled order items")
				}
			}
		}
		return nil, nil
	})

	return err
}

func (s *OrderService) CreateOrder(ctx context.Context, userID string, req models.CreateOrderRequest, r *http.Request, attributionSecret string) (models.Order, bool, error) {
	req.IdempotencyKey = strings.TrimSpace(req.IdempotencyKey)
	if req.IdempotencyKey == "" || len(req.IdempotencyKey) > 128 {
		return models.Order{}, false, errors.New("idempotency_key is required and must be at most 128 characters")
	}

	requestBytes, err := json.Marshal(struct {
		Items             []models.CartItemInput `json:"items"`
		ShippingAddressID string                 `json:"shipping_address_id"`
	}{Items: req.Items, ShippingAddressID: req.ShippingAddressID})
	if err != nil {
		return models.Order{}, false, errors.New("invalid request payload")
	}
	requestHash := fmt.Sprintf("%x", sha256.Sum256(requestBytes))

	promotionID := ""
	if cookie, err := r.Cookie("seek_attribution"); err == nil {
		promotionID, _ = affiliates.VerifyAttributionCookie(cookie.Value, attributionSecret, time.Now())
	}

	cartItems := make([]checkoutmodels.CartItem, len(req.Items))
	for index, item := range req.Items {
		cartItems[index] = checkoutmodels.CartItem{ProductID: item.ProductID, Quantity: item.Quantity}
	}

	session, err := s.repo.Client().StartSession()
	if err != nil {
		return models.Order{}, false, errors.New("failed to start order transaction")
	}
	defer session.EndSession(ctx)

	created := false
	var parentOrder models.Order

	_, err = session.WithTransaction(ctx, func(sessionCtx mongo.SessionContext) (any, error) {
		existing, findErr := s.repo.FindExistingOrderByIdempotency(sessionCtx, userID, req.IdempotencyKey)
		if findErr == nil {
			if existing.RequestHash != requestHash {
				return nil, ErrIdempotencyConflict
			}
			parentOrder = existing
			return nil, nil
		}
		if !errors.Is(findErr, mongo.ErrNoDocuments) {
			return nil, findErr
		}

		quote, quoteErr := checkoutsvc.NewCheckoutService(checkoutrepo.NewCheckoutRepository(s.db)).CalculateQuote(sessionCtx, cartItems)
		if quoteErr != nil {
			return nil, quoteErr
		}
		for _, item := range quote.Items {
			if item.InventoryTracked {
				if reserveErr := catalogrepo.ReserveStock(sessionCtx, s.db, item.ProductID, item.Quantity); reserveErr != nil {
					return nil, reserveErr
				}
			}
		}

		orderItems := make([]models.OrderItem, len(quote.Items))
		ledgerSvc := ledgersvc.NewLedgerService(ledgerrepos.NewLedgerRepository(s.db))
		for index, item := range quote.Items {
			affiliateUserID := ""
			affiliateCommissionBps := int64(0)
			affiliateCommissionMinor := int64(0)
			if promotionID != "" && item.AffiliateEnabled && item.AffiliateCommissionType == "percentage" &&
				item.AffiliateCommissionValueBps > 0 && item.AffiliateCommissionValueBps <= 10000 {
				promotion, promotionErr := s.repo.FindActivePromotionByProductAndID(sessionCtx, sessionCtx, promotionID, item.ProductID)
				if promotionErr != nil && !errors.Is(promotionErr, mongo.ErrNoDocuments) {
					return nil, promotionErr
				}
				if promotionErr == nil && promotion.UserID != "" && promotion.UserID != userID {
					platformFee, feeErr := ledgerSvc.PlatformFeeMinor(item.LineTotalMinor)
					if feeErr != nil {
						return nil, feeErr
					}
					affiliateCommissionMinor, feeErr = ledgerSvc.BasisPointAmountMinor(item.LineTotalMinor-platformFee, item.AffiliateCommissionValueBps)
					if feeErr != nil {
						return nil, feeErr
					}
					affiliateUserID = promotion.UserID
					affiliateCommissionBps = item.AffiliateCommissionValueBps
				}
			}
			orderItems[index] = models.OrderItem{
				ProductID:                item.ProductID,
				VendorID:                 item.VendorID,
				Name:                     item.Name,
				Quantity:                 item.Quantity,
				UnitPriceMinor:           item.UnitPriceMinor,
				LineTotalMinor:           item.LineTotalMinor,
				PlatformFeeMinor:         item.PlatformFeeMinor,
				InventoryTracked:         item.InventoryTracked,
				AffiliateUserID:          affiliateUserID,
				AffiliateCommissionBps:   affiliateCommissionBps,
				AffiliateCommissionMinor: affiliateCommissionMinor,
			}
		}

		parentOrder = models.Order{
			ID:                "order_" + primitive.NewObjectID().Hex(),
			CustomerID:        userID,
			IdempotencyKey:    req.IdempotencyKey,
			RequestHash:       requestHash,
			ShippingAddressID: strings.TrimSpace(req.ShippingAddressID),
			Items:             orderItems,
			Currency:          quote.Currency,
			SubtotalMinor:     quote.SubtotalMinor,
			ShippingMinor:     quote.ShippingMinor,
			TaxMinor:          quote.TaxMinor,
			TotalAmountMinor:  quote.TotalMinor,
			PaymentState:      "pending",
			OrderState:        "pending",
			CreatedAt:         time.Now().UTC(),
		}

		if err := s.repo.InsertOrder(sessionCtx, parentOrder); err != nil {
			return nil, err
		}

		vendorOrders := make(map[string]*models.VendorOrder)
		for _, item := range orderItems {
			vendorOrder := vendorOrders[item.VendorID]
			if vendorOrder == nil {
				vendorOrder = &models.VendorOrder{
					ID:               "vendor_order_" + parentOrder.ID + "_" + item.VendorID,
					ParentOrderID:    parentOrder.ID,
					VendorID:         item.VendorID,
					PaymentState:     "pending",
					FulfilmentStatus: "unfulfilled",
					CreatedAt:        parentOrder.CreatedAt,
				}
				vendorOrders[item.VendorID] = vendorOrder
			}
			vendorOrder.SubtotalMinor += item.LineTotalMinor
			vendorOrder.Items = append(vendorOrder.Items, item)
		}
		for _, vendorOrder := range vendorOrders {
			if err := s.repo.InsertVendorOrder(sessionCtx, vendorOrder); err != nil {
				return nil, err
			}
		}

		created = true
		return nil, nil
	})

	if mongo.IsDuplicateKeyError(err) {
		existing, findErr := s.repo.FindExistingOrderByIdempotency(ctx, userID, req.IdempotencyKey)
		if findErr == nil {
			if existing.RequestHash != requestHash {
				return models.Order{}, false, ErrIdempotencyConflict
			}
			return existing, false, nil
		}
	}

	return parentOrder, created, err
}

func validFulfilmentTransition(current string, next string) bool {
	switch current {
	case "unfulfilled":
		return next == "processing" || next == "shipped" || next == "fulfilled"
	case "processing":
		return next == "shipped" || next == "fulfilled"
	case "shipped":
		return next == "fulfilled"
	default:
		return false
	}
}
