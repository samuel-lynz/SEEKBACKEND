package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/samuel-lynz/SEEKBACKEND/internal/auth"
	catalogrepo "github.com/samuel-lynz/SEEKBACKEND/internal/catalog/repositories"
	checkoutsvc "github.com/samuel-lynz/SEEKBACKEND/internal/checkout/services"
	"github.com/samuel-lynz/SEEKBACKEND/internal/orders/models"
	"github.com/samuel-lynz/SEEKBACKEND/internal/orders/services"
	"go.mongodb.org/mongo-driver/mongo"
)

type OrderHandler struct {
	svc *services.OrderService
}

func NewOrderHandler(svc *services.OrderService) *OrderHandler {
	return &OrderHandler{svc: svc}
}

func (h *OrderHandler) HandleGetOrder() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionUser, ok := r.Context().Value(auth.UserContextKey).(auth.SessionUser)
		if !ok {
			http.Error(w, `{"error":"authorization required"}`, http.StatusUnauthorized)
			return
		}

		parts := strings.Split(r.URL.Path, "/")
		if len(parts) < 3 {
			http.Error(w, `{"error":"invalid order id"}`, http.StatusBadRequest)
			return
		}
		orderID := parts[len(parts)-1]

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		order, err := h.svc.GetCustomerOrder(ctx, orderID, sessionUser.UserID)
		if err != nil {
			http.Error(w, `{"error":"order not found or unauthorized"}`, http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(order)
	}
}

func (h *OrderHandler) HandleCancelOrder() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionUser, ok := r.Context().Value(auth.UserContextKey).(auth.SessionUser)
		if !ok {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}
		parts := strings.Split(r.URL.Path, "/")
		if len(parts) < 4 {
			http.Error(w, `{"error":"invalid order path"}`, http.StatusBadRequest)
			return
		}
		orderID := parts[len(parts)-2]

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		err := h.svc.CancelOrder(ctx, orderID, sessionUser.UserID)
		if errors.Is(err, mongo.ErrNoDocuments) {
			http.Error(w, `{"error":"order cannot be cancelled"}`, http.StatusNotFound)
			return
		}
		if err != nil {
			http.Error(w, `{"error":"failed to cancel order"}`, http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"status": "order_cancelled"})
	}
}

func (h *OrderHandler) HandleGetVendorOrders() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionUser, ok := r.Context().Value(auth.UserContextKey).(auth.SessionUser)
		if !ok {
			http.Error(w, `{"error":"authorization required"}`, http.StatusUnauthorized)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()

		vendorOrders, err := h.svc.GetVendorOrders(ctx, sessionUser.UserID)
		if err != nil {
			if err.Error() == "mongo: no documents in result" {
				http.Error(w, `{"error":"vendor profile not found"}`, http.StatusForbidden)
				return
			}
			http.Error(w, `{"error":"failed to fetch vendor orders"}`, http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(vendorOrders)
	}
}

func (h *OrderHandler) HandleVendorFulfilment() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionUser, ok := r.Context().Value(auth.UserContextKey).(auth.SessionUser)
		if !ok {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}
		parts := strings.Split(r.URL.Path, "/")
		if len(parts) < 4 {
			http.Error(w, `{"error":"invalid fulfilment path"}`, http.StatusBadRequest)
			return
		}
		vendorOrderID := parts[len(parts)-2]

		var req struct {
			FulfilmentStatus string `json:"fulfilment_status"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, `{"error":"invalid request payload"}`, http.StatusBadRequest)
			return
		}
		switch req.FulfilmentStatus {
		case "processing", "shipped", "fulfilled":
		default:
			http.Error(w, `{"error":"invalid fulfilment status"}`, http.StatusBadRequest)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		err := h.svc.UpdateVendorFulfilment(ctx, sessionUser.UserID, vendorOrderID, req.FulfilmentStatus)
		if errors.Is(err, mongo.ErrNoDocuments) {
			http.Error(w, `{"error":"vendor order not found"}`, http.StatusNotFound)
			return
		}
		if errors.Is(err, services.ErrInvalidFulfilmentTransition) {
			http.Error(w, `{"error":"invalid fulfilment status transition"}`, http.StatusConflict)
			return
		}
		if err != nil {
			if err.Error() == "mongo: no documents in result" {
				http.Error(w, `{"error":"vendor profile not found"}`, http.StatusForbidden)
				return
			}
			http.Error(w, `{"error":"failed to update fulfilment status"}`, http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"status": "fulfilment_updated", "fulfilment_status": req.FulfilmentStatus})
	}
}

func (h *OrderHandler) HandleCreateOrder(attributionSecrets ...string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionUser, ok := r.Context().Value(auth.UserContextKey).(auth.SessionUser)
		if !ok {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}

		var req models.CreateOrderRequest
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		decoder := json.NewDecoder(r.Body)
		if err := decoder.Decode(&req); err != nil {
			http.Error(w, `{"error":"invalid request payload"}`, http.StatusBadRequest)
			return
		}
		if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
			writeOrderError(w, http.StatusBadRequest, "request must contain a single JSON object")
			return
		}

		attributionSecret := ""
		if len(attributionSecrets) > 0 {
			attributionSecret = attributionSecrets[0]
		}

		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()

		parentOrder, created, err := h.svc.CreateOrder(ctx, sessionUser.UserID, req, r, attributionSecret)
		if errors.Is(err, services.ErrIdempotencyConflict) {
			writeOrderError(w, http.StatusConflict, "idempotency_key was already used for a different order")
			return
		}
		if errors.Is(err, checkoutsvc.ErrInvalidCart) || errors.Is(err, catalogrepo.ErrInvalidReservationQuantity) {
			writeOrderError(w, http.StatusBadRequest, "items must contain valid product IDs and quantities")
			return
		}
		if errors.Is(err, checkoutsvc.ErrProductUnavailable) || errors.Is(err, checkoutsvc.ErrInsufficientInventory) || errors.Is(err, catalogrepo.ErrInsufficientStock) {
			writeOrderError(w, http.StatusUnprocessableEntity, "one or more products are unavailable or out of stock")
			return
		}
		if err != nil {
			writeOrderError(w, http.StatusInternalServerError, "failed to create order")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if created {
			w.WriteHeader(http.StatusCreated)
		} else {
			w.WriteHeader(http.StatusOK)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"order_id": parentOrder.ID,
			"status":   "pending_payment",
		})
	}
}

func writeOrderError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}

// Add this helper to your handlers or use standard gorilla/chi/http.ServeMux patterns
func extractPathParameter(path string, targetSegmentIndex int) (string, error) {
	segments := strings.Split(strings.Trim(path, "/"), "/")
	if len(segments) <= targetSegmentIndex {
		return "", errors.New("invalid path structure")
	}
	return segments[targetSegmentIndex], nil
}
