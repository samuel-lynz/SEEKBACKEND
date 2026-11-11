package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/samuel-lynz/SEEKBACKEND/internal/auth"
	"github.com/samuel-lynz/SEEKBACKEND/internal/payouts/services"
)

type PayoutHandler struct {
	svc *services.PayoutService
}

func NewPayoutHandler(svc *services.PayoutService) *PayoutHandler {
	return &PayoutHandler{svc: svc}
}

// HandleRequestPayout handles POST /affiliate/payouts (Request payout)
func (h *PayoutHandler) HandleRequestPayout() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, ok := r.Context().Value(auth.UserContextKey).(auth.SessionUser)
		if !ok {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		http.Error(w, `{"error":"payouts are unavailable until balance reservation is implemented"}`, http.StatusServiceUnavailable)
	}
}

// HandleGetPayouts handles GET /affiliate/payouts (Track payouts)
func (h *PayoutHandler) HandleGetPayouts() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionUser, ok := r.Context().Value(auth.UserContextKey).(auth.SessionUser)
		if !ok {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		payouts, err := h.svc.GetPayouts(ctx, sessionUser.UserID)
		if err != nil {
			http.Error(w, `{"error":"failed to fetch payouts"}`, http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(payouts)
	}
}
