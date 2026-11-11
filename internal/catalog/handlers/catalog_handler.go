package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	authsvc "github.com/samuel-lynz/SEEKBACKEND/internal/auth/services"
	"github.com/samuel-lynz/SEEKBACKEND/internal/catalog/models"
	"github.com/samuel-lynz/SEEKBACKEND/internal/catalog/services"
)

type CatalogHandler struct {
	svc *services.CatalogService
}

func NewCatalogHandler(svc *services.CatalogService) *CatalogHandler {
	return &CatalogHandler{svc: svc}
}

func (h *CatalogHandler) HandleGetMyVendor() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionUser, ok := r.Context().Value(authsvc.UserContextKey).(authsvc.SessionUser)
		if !ok {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		vendor, err := h.svc.GetMyVendorStore(ctx, sessionUser.UserID)
		if err != nil {
			http.Error(w, `{"error":"vendor profile not found"}`, http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(vendor)
	}
}

func (h *CatalogHandler) HandleCreateProduct() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionUser, ok := r.Context().Value(authsvc.UserContextKey).(authsvc.SessionUser)
		if !ok {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}

		var product models.Product
		if err := json.NewDecoder(r.Body).Decode(&product); err != nil {
			http.Error(w, `{"error":"invalid request payload"}`, http.StatusBadRequest)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		createdProduct, err := h.svc.CreateProduct(ctx, sessionUser.UserID, product)
		if err != nil {
			status := http.StatusInternalServerError
			if err.Error() == "vendor profile not found" {
				status = http.StatusForbidden
			} else {
				status = http.StatusBadRequest
			}
			http.Error(w, `{"error":"`+err.Error()+`"}`, status)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(createdProduct)
	}
}

func (h *CatalogHandler) HandleUpdateProduct() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionUser, ok := r.Context().Value(authsvc.UserContextKey).(authsvc.SessionUser)
		if !ok {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}

		parts := strings.Split(r.URL.Path, "/")
		if len(parts) < 4 {
			http.Error(w, `{"error":"invalid product id"}`, http.StatusBadRequest)
			return
		}
		productID := parts[len(parts)-1]

		var updates map[string]any
		if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
			http.Error(w, `{"error":"invalid request payload"}`, http.StatusBadRequest)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		if err := h.svc.UpdateProduct(ctx, sessionUser.UserID, productID, updates); err != nil {
			http.Error(w, `{"error":"product not found or unauthorized"}`, http.StatusForbidden)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"status": "updated"})
	}
}

func (h *CatalogHandler) HandlePublishProduct() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(r.URL.Path, "/")
		if len(parts) < 5 {
			http.Error(w, `{"error":"invalid path"}`, http.StatusBadRequest)
			return
		}
		productID := parts[len(parts)-2]

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		if err := h.svc.PublishProduct(ctx, productID); err != nil {
			http.Error(w, `{"error":"failed to publish product"}`, http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"status": "published"})
	}
}

func (h *CatalogHandler) HandleBrowseProducts() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		products, err := h.svc.BrowseActiveProducts(ctx)
		if err != nil {
			http.Error(w, `{"error":"failed to fetch products"}`, http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(products)
	}
}
