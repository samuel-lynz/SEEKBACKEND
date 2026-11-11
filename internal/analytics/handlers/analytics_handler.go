package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/samuel-lynz/SEEKBACKEND/internal/analytics/services"
	"github.com/samuel-lynz/SEEKBACKEND/internal/auth"
)

type AnalyticsHandler struct {
	svc *services.AnalyticsService
}

func NewAnalyticsHandler(svc *services.AnalyticsService) *AnalyticsHandler {
	return &AnalyticsHandler{svc: svc}
}

func (h *AnalyticsHandler) HandleVendorAnalyticsSummary() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionUser, ok := r.Context().Value(auth.UserContextKey).(auth.SessionUser)
		if !ok {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		summary, err, statusCode := h.svc.GetVendorAnalyticsSummary(ctx, sessionUser.UserID)
		if err != nil {
			http.Error(w, `{"error":"`+err.Error()+`"}`, statusCode)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(summary)
	}
}

func (h *AnalyticsHandler) HandleAdminOverviewAnalytics() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		overview, err := h.svc.GetAdminOverviewAnalytics(ctx)
		if err != nil {
			http.Error(w, `{"error":"failed to fetch platform analytics"}`, http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(overview)
	}
}
