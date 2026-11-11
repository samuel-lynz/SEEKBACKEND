package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/samuel-lynz/SEEKBACKEND/internal/affiliates/services"
	"github.com/samuel-lynz/SEEKBACKEND/internal/auth"
)

type AffiliateHandler struct {
	svc *services.AffiliateService
}

func NewAffiliateHandler(svc *services.AffiliateService) *AffiliateHandler {
	return &AffiliateHandler{svc: svc}
}

func HandleGetAffiliateProducts(svc *services.AffiliateService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		products, err := svc.GetActiveProducts(ctx)
		if err != nil {
			http.Error(w, `{"error":"failed to fetch affiliate products"}`, http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(products)
	}
}

func HandleApplyProductPromotion(svc *services.AffiliateService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionUser, ok := r.Context().Value(auth.UserContextKey).(auth.SessionUser)
		if !ok {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}

		parts := strings.Split(r.URL.Path, "/")
		if len(parts) < 4 {
			http.Error(w, `{"error":"invalid product path"}`, http.StatusBadRequest)
			return
		}
		productID := parts[len(parts)-2]

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		affiliateProduct, err, statusCode := svc.ApplyProductPromotion(ctx, sessionUser.UserID, productID)
		if err != nil {
			http.Error(w, `{"error":"`+err.Error()+`"}`, statusCode)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		_ = json.NewEncoder(w).Encode(affiliateProduct)
	}
}

func HandleActivatePromotion() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":"affiliate promotion approval is not implemented"}`, http.StatusServiceUnavailable)
	}
}

func HandleApprovePromotion(svc *services.AffiliateService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		promotionID := r.PathValue("id")
		if promotionID == "" {
			http.Error(w, `{"error":"promotion ID is required"}`, http.StatusBadRequest)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		if err := svc.ApprovePromotion(ctx, promotionID); err != nil {
			if err.Error() == "pending promotion not found" {
				http.Error(w, `{"error":"pending promotion not found"}`, http.StatusNotFound)
			} else if err.Error() == "promotion product is unavailable" {
				http.Error(w, `{"error":"promotion product is unavailable"}`, http.StatusConflict)
			} else {
				http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusInternalServerError)
			}
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"promotion_id": promotionID, "status": "active"})
	}
}

func HandleGetAffiliateLinks(svc *services.AffiliateService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionUser, ok := r.Context().Value(auth.UserContextKey).(auth.SessionUser)
		if !ok {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		links, err := svc.GetActiveAffiliateLinks(ctx, sessionUser.UserID)
		if err != nil {
			http.Error(w, `{"error":"failed to fetch affiliate links"}`, http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"user_id": sessionUser.UserID, "links": links})
	}
}

func HandleGetAffiliateCommissions(svc *services.AffiliateService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionUser, ok := r.Context().Value(auth.UserContextKey).(auth.SessionUser)
		if !ok {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		commissions, err := svc.GetCommissions(ctx, sessionUser.UserID)
		if err != nil {
			http.Error(w, `{"error":"failed to fetch affiliate commissions"}`, http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(commissions)
	}
}

func HandleGetAffiliateBalance(svc *services.AffiliateService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionUser, ok := r.Context().Value(auth.UserContextKey).(auth.SessionUser)
		if !ok {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		pendingBalance, availableBalance, err := svc.GetBalance(ctx, sessionUser.UserID)
		if err != nil {
			http.Error(w, `{"error":"failed to fetch affiliate balance"}`, http.StatusInternalServerError)
			return
		}

		pendingAccount := "liability:affiliate_pending:" + sessionUser.UserID
		availableAccount := "liability:affiliate_available:" + sessionUser.UserID

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"pending_balance_minor":   pendingBalance,
			"available_balance_minor": availableBalance,
			"reserved_balance_minor":  int64(0),
			"currency":                "GHS",
		})
		_ = pendingAccount   // referenced for parity
		_ = availableAccount // referenced for parity
	}
}
