package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/samuel-lynz/SEEKBACKEND/internal/products/services"
)

type ProductHandler struct {
	svc *services.ProductService
}

func NewProductHandler(svc *services.ProductService) *ProductHandler {
	return &ProductHandler{svc: svc}
}

// HandleSearchProducts handles GET /products/search.
func (h *ProductHandler) HandleSearchProducts() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		searchQuery := strings.TrimSpace(query.Get("q"))
		category := strings.TrimSpace(query.Get("category"))
		sortBy := query.Get("sort")

		limit := 20
		if rawLimit := query.Get("limit"); rawLimit != "" {
			parsedLimit, err := strconv.Atoi(rawLimit)
			if err != nil || parsedLimit < 1 || parsedLimit > 100 {
				writeSearchError(w, http.StatusBadRequest, "limit must be between 1 and 100")
				return
			}
			limit = parsedLimit
		}

		var minPricePtr, maxPricePtr *int64
		if rawMin := query.Get("min_price"); rawMin != "" {
			minPrice, err := strconv.ParseInt(rawMin, 10, 64)
			if err != nil {
				writeSearchError(w, http.StatusBadRequest, "min_price must be a non-negative integer")
				return
			}
			minPricePtr = &minPrice
		}
		if rawMax := query.Get("max_price"); rawMax != "" {
			maxPrice, err := strconv.ParseInt(rawMax, 10, 64)
			if err != nil {
				writeSearchError(w, http.StatusBadRequest, "max_price must be a non-negative integer")
				return
			}
			maxPricePtr = &maxPrice
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		response, err := h.svc.SearchProducts(ctx, services.SearchParams{
			Query:    searchQuery,
			Category: category,
			SortBy:   sortBy,
			Limit:    limit,
			MinPrice: minPricePtr,
			MaxPrice: maxPricePtr,
			Cursor:   query.Get("cursor"),
		})
		if err != nil {
			status := http.StatusInternalServerError
			if err.Error() == "sort must be newest, price_asc, or price_desc" ||
				err.Error() == "search query or category is too long" ||
				err.Error() == "min_price must be a non-negative integer" ||
				err.Error() == "max_price must be a non-negative integer" ||
				err.Error() == "min_price cannot exceed max_price" ||
				err.Error() == "cursor is invalid or does not match the selected sort" {
				status = http.StatusBadRequest
			}
			writeSearchError(w, status, err.Error())
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			http.Error(w, `{"error":"failed to encode search results"}`, http.StatusInternalServerError)
		}
	}
}

func writeSearchError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}
