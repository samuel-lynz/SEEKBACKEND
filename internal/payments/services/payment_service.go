package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	ledgermodels "github.com/samuel-lynz/SEEKBACKEND/internal/ledger/models"
	ledgerrepo "github.com/samuel-lynz/SEEKBACKEND/internal/ledger/repositories"
	ledgersvc "github.com/samuel-lynz/SEEKBACKEND/internal/ledger/services"
	"github.com/samuel-lynz/SEEKBACKEND/internal/notifications"
	"github.com/samuel-lynz/SEEKBACKEND/internal/payments/models"
	"github.com/samuel-lynz/SEEKBACKEND/internal/payments/providers"
	"github.com/samuel-lynz/SEEKBACKEND/internal/payments/repositories"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

var (
	ErrInvalidPaymentEvent = errors.New("payment event does not match stored attempt")
	ErrOrderPaymentState   = errors.New("order or payment attempt is not in a payable state")
)

type PaymentService struct {
	repo *repositories.PaymentRepository
	db   *mongo.Database
}

func NewPaymentService(repo *repositories.PaymentRepository, db *mongo.Database) *PaymentService {
	return &PaymentService{repo: repo, db: db}
}

func (s *PaymentService) InitializePayment(ctx context.Context, userID string, req models.PaymentInitRequest, paystack *providers.PaystackProvider, notificationService *notifications.NotificationService, callbackURL string) (string, string, string, error) {
	if paystack == nil || paystack.SecretKey == "" {
		return "", "", "", errors.New("payment provider is not configured")
	}

	userEmail, err := s.repo.FindUserEmailByID(ctx, userID)
	if err != nil || userEmail == "" {
		return "", "", "", errors.New("user account not found or email unconfigured")
	}

	order, err := s.repo.FindPendingOrderByID(ctx, req.OrderID, userID)
	if err != nil {
		return "", "", "", errors.New("pending order not found")
	}
	if order.TotalAmountMinor <= 0 || order.Currency != "GHS" {
		return "", "", "", errors.New("order amount or currency is invalid")
	}

	reference := fmt.Sprintf("%s-%s", req.OrderID, req.IdempotencyKey)
	allocationLines := make([]ledgermodels.AllocationInputLine, len(order.Items))
	for index, item := range order.Items {
		allocationLines[index] = ledgermodels.AllocationInputLine{
			ProductID:                item.ProductID,
			VendorID:                 item.VendorID,
			Quantity:                 item.Quantity,
			GrossMinor:               item.LineTotalMinor,
			PlatformFeeMinor:         item.PlatformFeeMinor,
			AffiliateUserID:          item.AffiliateUserID,
			AffiliateCommissionBps:   item.AffiliateCommissionBps,
			AffiliateCommissionMinor: item.AffiliateCommissionMinor,
		}
	}

	ledgerSvc := ledgersvc.NewLedgerService(ledgerrepo.NewLedgerRepository(s.db))
	allocation, err := ledgerSvc.BuildOrderAllocation(
		req.OrderID,
		reference,
		order.Currency,
		order.SubtotalMinor,
		order.ShippingMinor,
		order.TotalAmountMinor,
		allocationLines,
		time.Now(),
	)
	if err != nil {
		return "", "", "", ledgermodels.ErrInvalidAllocation
	}

	allocation, err = ledgerSvc.PersistOrderAllocation(ctx, allocation)
	if err != nil {
		return "", "", "", err
	}

	existingAttempt, findErr := s.repo.FindPaymentAttemptByIdempotency(ctx, req.OrderID, req.IdempotencyKey)
	if findErr == nil {
		if existingAttempt.State != "initialized" || existingAttempt.AuthorizationURL == "" {
			return "", "", "", errors.New("payment attempt is no longer available")
		}
		return existingAttempt.AuthorizationURL, existingAttempt.Reference, allocation.ID, nil
	}

	authorizationURL, err := paystack.InitializeTransaction(userEmail, order.TotalAmountMinor, reference, callbackURL)
	if err != nil {
		return "", "", "", err
	}

	attempt := map[string]any{
		"order_id":          req.OrderID,
		"provider":          "paystack",
		"idempotency_key":   req.IdempotencyKey,
		"reference":         reference,
		"authorization_url": authorizationURL,
		"amount_minor":      order.TotalAmountMinor,
		"currency":          order.Currency,
		"state":             "initialized",
		"created_at":        time.Now(),
	}

	if err := s.repo.InsertPaymentAttempt(ctx, attempt); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			if existing, checkErr := s.repo.FindPaymentAttemptByIdempotency(ctx, req.OrderID, req.IdempotencyKey); checkErr == nil && existing.State == "initialized" {
				return existing.AuthorizationURL, existing.Reference, allocation.ID, nil
			}
		}
		return "", "", "", errors.New("failed to initialize payment attempt")
	}

	if notificationService != nil {
		body := fmt.Sprintf("Your payment for order %s is ready. Complete it here: %s", req.OrderID, authorizationURL)
		if notifyErr := notificationService.SendEmail(ctx, userEmail, "Complete your payment", body); notifyErr != nil {
			slog.Warn("payment notification email could not be sent", "order_id", req.OrderID, "error", notifyErr)
		}
	}

	return authorizationURL, reference, allocation.ID, nil
}

func (s *PaymentService) ProcessPaystackWebhook(ctx context.Context, body []byte, signature string, paystackSecret string) (string, error) {
	if paystackSecret == "" {
		return "", errors.New("webhook provider is not configured")
	}
	if !providers.VerifyWebhookSignature(signature, body, paystackSecret) {
		return "", errors.New("invalid webhook signature")
	}

	eventFingerprint := sha256.Sum256(body)
	eventID := hex.EncodeToString(eventFingerprint[:])

	var payload models.PaystackWebhookPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return "", errors.New("invalid webhook payload")
	}

	eventPayload := map[string]any{
		"_id":               eventID,
		"provider":          "paystack",
		"provider_event_id": eventID,
		"payload":           string(body),
		"processing_status": "processed",
		"created_at":        time.Now().UTC(),
	}

	session, err := s.repo.Client().StartSession()
	if err != nil {
		return "", errors.New("failed to process webhook")
	}
	defer session.EndSession(ctx)

	transactionResult, err := session.WithTransaction(ctx, func(sessionCtx mongo.SessionContext) (any, error) {
		if payload.Event == "charge.success" {
			if payload.Data.Reference == "" || payload.Data.Amount <= 0 || payload.Data.Currency != "GHS" || payload.Data.Status != "success" {
				return nil, ErrInvalidPaymentEvent
			}

			attempt, err := s.repo.FindPaymentAttemptByReference(ctx, sessionCtx, payload.Data.Reference, "paystack")
			if err != nil {
				return nil, err
			}
			if attempt.State == "succeeded" {
				return "duplicate_acknowledged", nil
			}
		}

		if err := s.repo.InsertPaymentEvent(ctx, sessionCtx, eventPayload); err != nil {
			return nil, err
		}
		if payload.Event != "charge.success" {
			return nil, s.repo.UpdatePaymentEventStatus(ctx, sessionCtx, eventID, "ignored")
		}
		if payload.Data.Reference == "" || payload.Data.Amount <= 0 || payload.Data.Currency != "GHS" || payload.Data.Status != "success" {
			return nil, ErrInvalidPaymentEvent
		}

		attempt, err := s.repo.FindPaymentAttemptByReference(ctx, sessionCtx, payload.Data.Reference, "paystack")
		if err != nil {
			return nil, err
		}
		if attempt.State == "succeeded" {
			return "duplicate_acknowledged", nil
		}
		if attempt.State != "initialized" {
			return nil, ErrOrderPaymentState
		}
		if attempt.AmountMinor != payload.Data.Amount || attempt.Currency != payload.Data.Currency {
			return nil, ErrInvalidPaymentEvent
		}

		allocation, err := s.repo.FindLedgerAllocationForCapture(ctx, sessionCtx, attempt.OrderID, payload.Data.Reference)
		if err != nil {
			return nil, err
		}
		if allocation.Status == "captured" {
			return "duplicate_acknowledged", nil
		}
		if allocation.TotalMinor != payload.Data.Amount || allocation.Currency != payload.Data.Currency || allocation.SnapshotHash == "" {
			return nil, ErrInvalidPaymentEvent
		}

		order, err := s.repo.FindOrderForWebhookCapture(ctx, sessionCtx, attempt.OrderID, payload.Data.Amount, payload.Data.Currency)
		if err != nil {
			return nil, err
		}
		if order.PaymentState == "paid" {
			return "duplicate_acknowledged", nil
		}

		affiliateCommissionRecords := make([]any, 0)
		for vendorID, commissions := range allocation.CommissionsByVendor {
			for affiliateID, amount := range commissions {
				affiliateCommissionRecords = append(affiliateCommissionRecords, bson.M{
					"_id":               payload.Data.Reference + ":" + vendorID + ":" + affiliateID,
					"affiliate_user_id": affiliateID,
					"order_id":          attempt.OrderID,
					"vendor_order_id":   "vendor_order_" + attempt.OrderID + "_" + vendorID,
					"vendor_id":         vendorID,
					"reference":         payload.Data.Reference,
					"amount_minor":      amount,
					"currency":          order.Currency,
					"status":            "pending",
					"created_at":        time.Now().UTC(),
				})
			}
		}

		ledgerSvc := ledgersvc.NewLedgerService(ledgerrepo.NewLedgerRepository(s.db))
		paymentEntries, err := ledgerSvc.BuildOrderPaymentEntriesWithAllocations(
			payload.Data.Reference,
			order.Currency,
			order.TotalAmountMinor,
			order.ShippingMinor,
			allocation.VendorSubtotals,
			allocation.PlatformFeesByVendor,
			allocation.CommissionsByVendor,
			time.Now(),
		)
		if err != nil {
			return nil, err
		}

		if err := ledgerSvc.InsertBalancedEntries(sessionCtx, paymentEntries); err != nil {
			return nil, err
		}

		if err := s.repo.InsertAffiliateCommissions(ctx, sessionCtx, affiliateCommissionRecords); err != nil {
			if mongo.IsDuplicateKeyError(err) {
				return "duplicate_acknowledged", nil
			}
			return nil, err
		}

		if err := s.repo.CaptureOrderAndAttempt(ctx, sessionCtx, attempt.OrderID, payload.Data.Reference, payload.Data.Amount, payload.Data.Currency, time.Now().UTC()); err != nil {
			if mongo.IsDuplicateKeyError(err) || errors.Is(err, mongo.ErrNoDocuments) {
				var currentAttempt struct {
					State string `bson:"state"`
				}
				_ = s.db.Collection("payment_attempts").FindOne(sessionCtx, bson.M{"reference": payload.Data.Reference, "provider": "paystack"}).Decode(&currentAttempt)
				if currentAttempt.State == "succeeded" {
					return "duplicate_acknowledged", nil
				}
			}
			return nil, ErrOrderPaymentState
		}

		return nil, nil
	})

	if mongo.IsDuplicateKeyError(err) {
		return "duplicate_acknowledged", nil
	}
	if err != nil {
		return "", err
	}
	if status, ok := transactionResult.(string); ok && status == "duplicate_acknowledged" {
		return status, nil
	}

	return "processed", nil
}

func (s *PaymentService) HandlePaymentWebhookGeneric(ctx context.Context, event models.WebhookEvent) error {
	collection := s.db.Collection("payment_events")
	event.ProcessingStatus = "pending"
	_, err := collection.InsertOne(ctx, event)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return nil
		}
		return err
	}
	return s.persistOutboxJob(ctx, s.db, "process_financial_allocation", event.ProviderEventID)
}

func (s *PaymentService) persistOutboxJob(ctx context.Context, db *mongo.Database, jobType string, payloadRef string) error {
	return nil
}
