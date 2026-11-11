package services

import (
	"context"
	"math/big"
	"time"

	ordermodels "github.com/samuel-lynz/SEEKBACKEND/internal/orders/models"
	"github.com/samuel-lynz/SEEKBACKEND/internal/refunds/models"
	"github.com/samuel-lynz/SEEKBACKEND/internal/refunds/repositories"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type RefundService struct {
	repo *repositories.RefundRepository
}

func NewRefundService(repo *repositories.RefundRepository) *RefundService {
	return &RefundService{repo: repo}
}

func (s *RefundService) RequestRefund(ctx context.Context, customerID string, orderID string, req models.RefundRequest) (string, error) {
	session, err := s.repo.Client().StartSession()
	if err != nil {
		return "", err
	}
	defer session.EndSession(ctx)

	var refundID string
	_, err = session.WithTransaction(ctx, func(sessionCtx mongo.SessionContext) (any, error) {
		order, err := s.repo.FindOrderByIDAndCustomer(ctx, sessionCtx, orderID, customerID)
		if err != nil {
			return nil, err
		}
		if order.PaymentState != "paid" || order.TotalAmountMinor <= 0 {
			return nil, models.ErrRefundOrderNotPaid
		}

		itemLimit := order.TotalAmountMinor
		if req.ItemID != "" {
			itemFound := false
			for index, item := range order.Items {
				if item.ProductID == req.ItemID {
					itemLimit = item.LineTotalMinor + proportionalShipping(order.ShippingMinor, order.Items, index, order.SubtotalMinor)
					itemFound = true
					break
				}
			}
			if !itemFound {
				return nil, models.ErrRefundItemNotFound
			}
		}

		previousRefunds, err := s.repo.FindPreviousRefunds(ctx, sessionCtx, orderID)
		if err != nil {
			return nil, err
		}

		var orderRefunded, itemRefunded int64
		for _, previous := range previousRefunds {
			orderRefunded += previous.RequestedAmount
			if previous.ItemID == req.ItemID {
				itemRefunded += previous.RequestedAmount
			}
		}

		if req.RequestedAmount > order.TotalAmountMinor-orderRefunded || req.RequestedAmount > itemLimit-itemRefunded {
			return nil, models.ErrRefundAmountExceeded
		}

		matchedCount, err := s.repo.IncrementRefundsRequested(ctx, sessionCtx, orderID, customerID, req.RequestedAmount)
		if err != nil {
			return nil, err
		}
		if matchedCount != 1 {
			return nil, models.ErrRefundOrderNotPaid
		}

		refundID = "refund_" + primitive.NewObjectID().Hex()
		refund := models.Refund{
			ID:              refundID,
			OrderID:         orderID,
			ItemID:          req.ItemID,
			RequestedAmount: req.RequestedAmount,
			Currency:        order.Currency,
			Reason:          req.Reason,
			Status:          "pending",
			CreatedAt:       time.Now().UTC(),
		}

		if err := s.repo.InsertRefund(ctx, sessionCtx, refund); err != nil {
			return nil, err
		}

		return nil, nil
	})

	if err != nil {
		return "", err
	}

	return refundID, nil
}

func proportionalShipping(shippingMinor int64, items []ordermodels.OrderItem, itemIndex int, orderSubtotalMinor int64) int64 {
	if shippingMinor <= 0 || orderSubtotalMinor <= 0 || itemIndex < 0 || itemIndex >= len(items) {
		return 0
	}
	if itemIndex == len(items)-1 {
		var allocated int64
		for index := 0; index < itemIndex; index++ {
			allocated += proportionalShipping(shippingMinor, items, index, orderSubtotalMinor)
		}
		return shippingMinor - allocated
	}
	product := new(big.Int).Mul(big.NewInt(shippingMinor), big.NewInt(items[itemIndex].LineTotalMinor))
	product.Div(product, big.NewInt(orderSubtotalMinor))
	if !product.IsInt64() {
		return 0
	}
	return product.Int64()
}
