package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/samuel-lynz/SEEKBACKEND/internal/shipping/models"
	"github.com/samuel-lynz/SEEKBACKEND/internal/shipping/services"
)

type ShippingHandler struct {
	svc *services.ShippingService
}

func NewShippingHandler(svc *services.ShippingService) *ShippingHandler {
	return &ShippingHandler{svc: svc}
}

// HandleCalculateShipping handles POST /shipping/calculate
// Computes exact courier rates in pesewas minor units based on dynamic regional shipping zones in Ghana.
func (h *ShippingHandler) HandleCalculateShipping() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req models.ShippingCalcRequest
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		decoder := json.NewDecoder(r.Body)
		if err := decoder.Decode(&req); err != nil {
			writeShippingError(w, http.StatusBadRequest, "invalid request payload")
			return
		}
		if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
			writeShippingError(w, http.StatusBadRequest, "request must contain a single JSON object")
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		resp, err := h.svc.CalculateShipping(ctx, req)
		if err != nil {
			status := http.StatusBadRequest
			if errors.Is(err, services.ErrUnsupportedRegion) {
				status = http.StatusBadRequest
			} else if errors.Is(err, services.ErrInvalidCity) || errors.Is(err, services.ErrInvalidWeight) {
				status = http.StatusBadRequest
			}
			writeShippingError(w, status, err.Error())
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			return
		}
	}
}

func writeShippingError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}
