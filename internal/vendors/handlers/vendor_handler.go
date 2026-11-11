package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/samuel-lynz/SEEKBACKEND/internal/auth"
	"github.com/samuel-lynz/SEEKBACKEND/internal/vendors/models"
	"github.com/samuel-lynz/SEEKBACKEND/internal/vendors/services"
)

type VendorHandler struct {
	svc *services.VendorService
}

func NewVendorHandler(svc *services.VendorService) *VendorHandler {
	return &VendorHandler{svc: svc}
}

// HandleGetOrder handles GET /orders/{id} (Read own order)
func (h *VendorHandler) HandleGetOrder() http.HandlerFunc {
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

// HandleCancelOrder handles POST /orders/{id}/cancel (Request cancellation)
func (h *VendorHandler) HandleCancelOrder() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(r.URL.Path, "/")
		if len(parts) < 4 {
			http.Error(w, `{"error":"invalid order path"}`, http.StatusBadRequest)
			return
		}
		orderID := parts[len(parts)-2]

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		err := h.svc.CancelOrder(ctx, orderID)
		if err != nil {
			http.Error(w, `{"error":"order cannot be cancelled"}`, http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"status": "order_cancelled"})
	}
}

// HandleGetVendorOrders handles GET /vendor/orders (Read vendor-specific orders)
func (h *VendorHandler) HandleGetVendorOrders() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionUser, ok := r.Context().Value(auth.UserContextKey).(auth.SessionUser)
		if !ok {
			http.Error(w, `{"error":"authorization required"}`, http.StatusUnauthorized)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		vendorOrders, err := h.svc.GetVendorOrders(ctx, sessionUser.UserID)
		if err != nil {
			http.Error(w, `{"error":"vendor profile not found"}`, http.StatusForbidden)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(vendorOrders)
	}
}

// HandleVendorFulfilment handles POST /vendor/orders/{id}/fulfilment (Manage vendor order fulfilment)
func (h *VendorHandler) HandleVendorFulfilment() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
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

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		err := h.svc.UpdateVendorFulfilment(ctx, vendorOrderID, req.FulfilmentStatus)
		if err != nil {
			http.Error(w, `{"error":"failed to update fulfilment status"}`, http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"status": "fulfilment_updated", "fulfilment_status": req.FulfilmentStatus})
	}
}

// HandleCreateVendor handles POST /vendors
func (h *VendorHandler) HandleCreateVendor() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionUser, ok := r.Context().Value(auth.UserContextKey).(auth.SessionUser)
		if !ok {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}

		var req models.VendorApplicationRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, `{"error":"invalid request payload"}`, http.StatusBadRequest)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		vendor, err := h.svc.CreateVendor(ctx, sessionUser.UserID, req)
		if err != nil {
			http.Error(w, `{"error":"failed to create vendor application"}`, http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]any{
			"status":              "success",
			"vendor_id":           vendor.ID,
			"verification_status": vendor.VerificationStatus,
		})
	}
}

// HandleGetMyVendor handles GET /vendors/me (Read own store)
func (h *VendorHandler) HandleGetMyVendor() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionUser, ok := r.Context().Value(auth.UserContextKey).(auth.SessionUser)
		if !ok {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		vendor, err := h.svc.GetMyVendor(ctx, sessionUser.UserID)
		if err != nil {
			http.Error(w, `{"error":"vendor profile not found"}`, http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(vendor)
	}
}

// HandleUpdateVendorProduct handles PATCH /vendor/products/{id}.
func (h *VendorHandler) HandleUpdateVendorProduct() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionUser, ok := r.Context().Value(auth.UserContextKey).(auth.SessionUser)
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

		err := h.svc.UpdateVendorProduct(ctx, sessionUser.UserID, productID, updates)
		if err != nil {
			if err.Error() == services.ErrVendorProfileNotFound.Error() {
				http.Error(w, `{"error":"vendor profile not found"}`, http.StatusForbidden)
				return
			}
			http.Error(w, `{"error":"product not found or unauthorized"}`, http.StatusForbidden)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"status": "updated"})
	}
}

// HandleUpdateProduct is kept as a compatibility alias.
func (h *VendorHandler) HandleUpdateProduct() http.HandlerFunc {
	return h.HandleUpdateVendorProduct()
}

// HandlePublishProduct handles POST /vendor/products/{id}/publish
func (h *VendorHandler) HandlePublishProduct() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionUser, ok := r.Context().Value(auth.UserContextKey).(auth.SessionUser)
		if !ok {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}
		parts := strings.Split(r.URL.Path, "/")
		if len(parts) < 5 {
			http.Error(w, `{"error":"invalid path"}`, http.StatusBadRequest)
			return
		}
		productID := parts[len(parts)-2]

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		err := h.svc.PublishProduct(ctx, sessionUser.UserID, productID)
		if err != nil {
			if err.Error() == services.ErrVendorProfileNotFound.Error() {
				http.Error(w, `{"error":"vendor profile not found"}`, http.StatusForbidden)
				return
			}
			if err.Error() == services.ErrDraftProductNotFound.Error() {
				http.Error(w, `{"error":"draft product not found"}`, http.StatusNotFound)
				return
			}
			http.Error(w, `{"error":"failed to publish product"}`, http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"status": "published"})
	}
}

// HandleBrowseProducts handles GET /products (Browse marketplace products)
func (h *VendorHandler) HandleBrowseProducts() http.HandlerFunc {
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

// Add this helper to your handlers or use standard gorilla/chi/http.ServeMux patterns
func extractPathParameter(path string, targetSegmentIndex int) (string, error) {
	segments := strings.Split(strings.Trim(path, "/"), "/")
	if len(segments) <= targetSegmentIndex {
		return "", errors.New("invalid path structure")
	}
	return segments[targetSegmentIndex], nil
}
