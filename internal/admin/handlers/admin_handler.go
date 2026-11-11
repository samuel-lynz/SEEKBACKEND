package handlers

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/samuel-lynz/SEEKBACKEND/internal/admin/services"
	"github.com/samuel-lynz/SEEKBACKEND/internal/auth"
)

type AdminHandler struct {
	svc *services.AdminService
}

func NewAdminHandler(svc *services.AdminService) *AdminHandler {
	return &AdminHandler{svc: svc}
}

func (h *AdminHandler) HandleVerifyVendor() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionUser, ok := r.Context().Value(auth.UserContextKey).(auth.SessionUser)
		if !ok {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}

		parts := strings.Split(r.URL.Path, "/")
		if len(parts) < 4 {
			http.Error(w, `{"error":"invalid path"}`, http.StatusBadRequest)
			return
		}
		vendorID := parts[len(parts)-2]

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		if err := h.svc.VerifyVendor(ctx, sessionUser.UserID, vendorID); err != nil {
			http.Error(w, `{"error":"failed to verify vendor"}`, http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]any{
			"status":    "success",
			"vendor_id": vendorID,
			"verified":  true,
		}); err != nil {
			slog.Error("failed to encode verify vendor response", "error", err)
		}
	}
}

func (h *AdminHandler) HandleModerateProduct() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(r.URL.Path, "/")
		if len(parts) < 4 {
			http.Error(w, `{"error":"invalid path"}`, http.StatusBadRequest)
			return
		}
		productID := parts[len(parts)-2]

		var req struct {
			Action string `json:"action"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, `JSON payload error`, http.StatusBadRequest)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		newState, err := h.svc.ModerateProduct(ctx, productID, req.Action)
		if err != nil {
			http.Error(w, `{"error":"failed to moderate product"}`, http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]any{
			"product_id": productID,
			"status":     newState,
		}); err != nil {
			slog.Error("failed to encode moderate product response", "error", err)
		}
	}
}

func (h *AdminHandler) HandleGetReconciliationExceptions() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		exceptions, err := h.svc.GetReconciliationExceptions(ctx)
		if err != nil {
			http.Error(w, `{"error":"failed to fetch exceptions"}`, http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(exceptions); err != nil {
			slog.Error("failed to encode reconciliation exceptions response", "error", err)
		}
	}
}

func (h *AdminHandler) HandleResolveReconciliationException() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionUser, ok := r.Context().Value(auth.UserContextKey).(auth.SessionUser)
		if !ok {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}

		parts := strings.Split(r.URL.Path, "/")
		if len(parts) < 4 {
			http.Error(w, `{"error":"invalid path"}`, http.StatusBadRequest)
			return
		}
		exceptionID := parts[len(parts)-2]

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		if err := h.svc.ResolveReconciliationException(ctx, sessionUser.UserID, exceptionID); err != nil {
			http.Error(w, `{"error":"failed to resolve exception"}`, http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]any{
			"exception_id": exceptionID,
			"status":       "resolved",
			"audit_logged": true,
		}); err != nil {
			slog.Error("failed to encode resolve exception response", "error", err)
		}
	}
}
