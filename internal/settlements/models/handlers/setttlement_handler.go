package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/samuel-lynz/SEEKBACKEND/internal/auth"
	"github.com/samuel-lynz/SEEKBACKEND/internal/settlements/services"
)

type SettlementHandler struct {
	svc *services.SettlementService
}

func NewSettlementHandler(svc *services.SettlementService) *SettlementHandler {
	return &SettlementHandler{svc: svc}
}

// HandleGetVendorSettlements handles GET /vendor/settlements (Read own settlement statements)
func (h *SettlementHandler) HandleGetVendorSettlements() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionUser, ok := r.Context().Value(auth.UserContextKey).(auth.SessionUser)
		if !ok {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		settlementList, err := h.svc.GetVendorSettlements(ctx, sessionUser.UserID)
		if err != nil {
			if err.Error() == "vendor profile not found" {
				http.Error(w, `{"error":"vendor profile not found"}`, http.StatusForbidden)
				return
			}
			http.Error(w, `{"error":"failed to fetch settlements"}`, http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(settlementList)
	}
}
