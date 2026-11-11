package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/samuel-lynz/SEEKBACKEND/internal/auth"
	"github.com/samuel-lynz/SEEKBACKEND/internal/media/models"
	"github.com/samuel-lynz/SEEKBACKEND/internal/media/services"
)

type MediaHandler struct {
    mediaSvc *services.MediaService
}

func NewMediaHandler(mediaSvc *services.MediaService) *MediaHandler {
    return &MediaHandler{mediaSvc: mediaSvc}
}

// HandleGeneratePresignURL handles POST /assets/presign and returns a Cloudflare R2 upload URL for images or videos.
func (h *MediaHandler) HandleGeneratePresignURL() http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        sessionUser, ok := r.Context().Value(auth.UserContextKey).(auth.SessionUser)
        if !ok {
            writeJSONError(w, http.StatusUnauthorized, "unauthorized")
            return
        }

        var req models.PresignRequest
        r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
        if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
            writeJSONError(w, http.StatusBadRequest, "invalid request payload")
            return
        }

        ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
        defer cancel()

        presignData, err := h.mediaSvc.GeneratePresignData(ctx, sessionUser.UserID, req)
        if err != nil {
            status := http.StatusBadRequest
            if err.Error() == "Cloudflare R2 storage is not configured" {
                status = http.StatusServiceUnavailable
            } else if err.Error() == "failed to initialize asset record" {
                status = http.StatusInternalServerError
            }
            writeJSONError(w, status, err.Error())
            return
        }

        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusCreated)
        _ = json.NewEncoder(w).Encode(presignData)
    }
}

func writeJSONError(w http.ResponseWriter, status int, message string) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    _ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}