package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/samuel-lynz/SEEKBACKEND/internal/auth"
	ledgermodels "github.com/samuel-lynz/SEEKBACKEND/internal/ledger/models"
	"github.com/samuel-lynz/SEEKBACKEND/internal/notifications"
	"github.com/samuel-lynz/SEEKBACKEND/internal/payments/models"
	"github.com/samuel-lynz/SEEKBACKEND/internal/payments/providers"
	"github.com/samuel-lynz/SEEKBACKEND/internal/payments/services"
)

type PaymentHandler struct {
	svc *services.PaymentService
}

func NewPaymentHandler(svc *services.PaymentService) *PaymentHandler {
	return &PaymentHandler{svc: svc}
}

// HandleInitializePayment handles POST /payments/initialize
func (h *PaymentHandler) HandleInitializePayment(paystack *providers.PaystackProvider, notificationService *notifications.NotificationService, callbackURL string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionUser, ok := r.Context().Value(auth.UserContextKey).(auth.SessionUser)
		if !ok {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}

		var req models.PaymentInitRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, `{"error":"invalid request payload"}`, http.StatusBadRequest)
			return
		}
		if !strings.EqualFold(req.Provider, "paystack") {
			http.Error(w, `{"error":"unsupported payment provider"}`, http.StatusBadRequest)
			return
		}
		if req.OrderID == "" || req.IdempotencyKey == "" {
			http.Error(w, `{"error":"order_id and idempotency_key are required"}`, http.StatusBadRequest)
			return
		}
		req.IdempotencyKey = strings.TrimSpace(req.IdempotencyKey)
		if len(req.IdempotencyKey) > 128 {
			http.Error(w, `{"error":"idempotency_key is too long"}`, http.StatusBadRequest)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		authURL, reference, allocationID, err := h.svc.InitializePayment(ctx, sessionUser.UserID, req, paystack, notificationService, callbackURL)
		if err != nil {
			status := http.StatusInternalServerError
			if err.Error() == "payment provider is not configured" {
				status = http.StatusServiceUnavailable
			} else if err.Error() == "pending order not found" || err.Error() == "user account not found or email unconfigured" {
				status = http.StatusNotFound
			} else if err.Error() == "order amount or currency is invalid" {
				status = http.StatusBadRequest
			} else if errors.Is(err, ledgermodels.ErrInvalidAllocation) || err.Error() == "payment attempt is no longer available" {
				status = http.StatusConflict
			} else {
				status = http.StatusBadGateway
			}
			http.Error(w, `{"error":"`+err.Error()+`"}`, status)
			return
		}

		writePaymentInitResponse(w, authURL, reference, allocationID)
	}
}

// HandleProviderWebhook handles POST /payments/webhooks/{provider}
func (h *PaymentHandler) HandleProviderWebhook(paystackSecret string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		provider := r.PathValue("provider")
		if provider != "paystack" {
			http.Error(w, `{"error":"unsupported webhook provider"}`, http.StatusNotFound)
			return
		}
		if paystackSecret == "" {
			http.Error(w, `{"error":"webhook provider is not configured"}`, http.StatusServiceUnavailable)
			return
		}

		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
		if err != nil {
			http.Error(w, `{"error":"invalid webhook payload"}`, http.StatusBadRequest)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		status, err := h.svc.ProcessPaystackWebhook(ctx, body, r.Header.Get("x-paystack-signature"), paystackSecret)
		if err != nil {
			if errors.Is(err, services.ErrInvalidPaymentEvent) || errors.Is(err, services.ErrOrderPaymentState) {
				http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusUnprocessableEntity)
				return
			}
			if err.Error() == "invalid webhook signature" {
				http.Error(w, `{"error":"invalid webhook signature"}`, http.StatusUnauthorized)
				return
			}
			slog.Error("failed to process webhook", "error", err)
			http.Error(w, `{"error":"webhook event could not be applied"}`, http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]string{"status": status})
	}
}

func writePaymentInitResponse(w http.ResponseWriter, authorizationURL string, reference string, allocationID string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status":            "initialized",
		"authorization_url": authorizationURL,
		"reference":         reference,
		"allocation_id":     allocationID,
	})
}
