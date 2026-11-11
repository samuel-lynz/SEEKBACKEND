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
	"github.com/samuel-lynz/SEEKBACKEND/internal/refunds/models"
	"github.com/samuel-lynz/SEEKBACKEND/internal/refunds/services"
	"go.mongodb.org/mongo-driver/mongo"
)

type RefundHandler struct {
	svc *services.RefundService
}

func NewRefundHandler(svc *services.RefundService) *RefundHandler {
	return &RefundHandler{svc: svc}
}

// HandleRequestRefund handles POST /orders/{id}/refund-requests (Request eligible refund)
func (h *RefundHandler) HandleRequestRefund() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionUser, ok := r.Context().Value(auth.UserContextKey).(auth.SessionUser)
		if !ok {
			writeRefundError(w, http.StatusUnauthorized, "unauthorized")
			return
		}

		parts := strings.Split(r.URL.Path, "/")
		if len(parts) < 4 {
			writeRefundError(w, http.StatusBadRequest, "invalid refund path")
			return
		}
		orderID := parts[len(parts)-2] // /orders/{id}/refund-requests

		var req models.RefundRequest
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		decoder := json.NewDecoder(r.Body)
		if err := decoder.Decode(&req); err != nil {
			writeRefundError(w, http.StatusBadRequest, "invalid request payload")
			return
		}
		if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
			writeRefundError(w, http.StatusBadRequest, "request must contain a single JSON object")
			return
		}

		req.ItemID = strings.TrimSpace(req.ItemID)
		req.Reason = strings.TrimSpace(req.Reason)
		if req.RequestedAmount <= 0 || len(req.ItemID) > 128 || req.Reason == "" || len(req.Reason) > 500 {
			writeRefundError(w, http.StatusBadRequest, "positive requested_amount and a reason of at most 500 characters are required")
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()

		refundID, err := h.svc.RequestRefund(ctx, sessionUser.UserID, orderID, req)
		if errors.Is(err, mongo.ErrNoDocuments) {
			writeRefundError(w, http.StatusNotFound, "order not found")
			return
		}
		if errors.Is(err, models.ErrRefundItemNotFound) {
			writeRefundError(w, http.StatusNotFound, "order item not found")
			return
		}
		if errors.Is(err, models.ErrRefundOrderNotPaid) {
			writeRefundError(w, http.StatusConflict, "only paid orders can be refunded")
			return
		}
		if errors.Is(err, models.ErrRefundAmountExceeded) {
			writeRefundError(w, http.StatusUnprocessableEntity, "requested refund exceeds the remaining refundable amount")
			return
		}
		if err != nil {
			writeRefundError(w, http.StatusInternalServerError, "failed to submit refund request")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{"refund_id": refundID, "status": "refund_requested"})
	}
}

func writeRefundError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}
