package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/samuel-lynz/SEEKBACKEND/internal/checkout/models"
	"github.com/samuel-lynz/SEEKBACKEND/internal/checkout/services"
)

type CheckoutHandler struct {
	svc *services.CheckoutService
}

func NewCheckoutHandler(svc *services.CheckoutService) *CheckoutHandler {
	return &CheckoutHandler{svc: svc}
}

// HandleCheckoutQuote handles POST /checkout/quote.
func (h *CheckoutHandler) HandleCheckoutQuote() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req models.QuoteRequest
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		decoder := json.NewDecoder(r.Body)
		if err := decoder.Decode(&req); err != nil {
			writeQuoteError(w, http.StatusBadRequest, "invalid request payload")
			return
		}
		if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
			writeQuoteError(w, http.StatusBadRequest, "request must contain a single JSON object")
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		quote, err := h.svc.CalculateQuote(ctx, req.Items)
		if err != nil {
			switch {
			case errors.Is(err, services.ErrInvalidCart):
				writeQuoteError(w, http.StatusBadRequest, "items must contain valid product IDs and quantities")
			case errors.Is(err, services.ErrProductUnavailable):
				writeQuoteError(w, http.StatusUnprocessableEntity, "one or more products are unavailable")
			case errors.Is(err, services.ErrInsufficientInventory):
				writeQuoteError(w, http.StatusUnprocessableEntity, "insufficient inventory for one or more products")
			case errors.Is(err, services.ErrUnsupportedCurrency):
				writeQuoteError(w, http.StatusUnprocessableEntity, "all products in a checkout must use GHS")
			case errors.Is(err, services.ErrInvalidProductPrice), errors.Is(err, services.ErrQuoteTotalOverflow):
				writeQuoteError(w, http.StatusUnprocessableEntity, "checkout total is invalid")
			default:
				writeQuoteError(w, http.StatusInternalServerError, "failed to load products for checkout")
			}
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(quote)
	}
}

func writeQuoteError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}
