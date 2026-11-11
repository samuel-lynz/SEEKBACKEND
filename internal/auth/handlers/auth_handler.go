package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/samuel-lynz/SEEKBACKEND/internal/auth/models"
	"github.com/samuel-lynz/SEEKBACKEND/internal/auth/services"
)

type AuthHandler struct {
	authSvc *services.AuthService
}

func NewAuthHandler(authSvc *services.AuthService) *AuthHandler {
	return &AuthHandler{authSvc: authSvc}
}

func (h *AuthHandler) HandleRegister() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req models.RegisterRequest
		if err := decodeAuthRequest(w, r, &req); err != nil {
			writeAuthError(w, http.StatusBadRequest, "invalid request payload")
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		user, err := h.authSvc.RegisterUser(ctx, req.Email, req.Password)
		if err != nil {
			status := http.StatusInternalServerError
			if err.Error() == "valid email and password of 12 to 72 bytes are required" {
				status = http.StatusBadRequest
			} else if err.Error() == "an account with this email already exists" {
				status = http.StatusConflict
			}
			writeAuthError(w, status, err.Error())
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"message": "user registered successfully",
			"user_id": user.ID,
			"email":   user.Email,
		})
	}
}

func (h *AuthHandler) HandleLogin() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req models.LoginRequest
		if err := decodeAuthRequest(w, r, &req); err != nil {
			writeAuthError(w, http.StatusBadRequest, "invalid request payload")
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		tokens, err := h.authSvc.LoginUser(ctx, req.Email, req.Password)
		if err != nil {
			status := http.StatusUnauthorized
			if err.Error() == "authentication is not configured" {
				status = http.StatusServiceUnavailable
			}
			writeAuthError(w, status, err.Error())
			return
		}

		writeTokenResponse(w, http.StatusOK, tokens.AccessToken, tokens.RefreshToken)
	}
}

func (h *AuthHandler) HandleRefresh() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			RefreshToken string `json:"refresh_token"`
		}
		if err := decodeAuthRequest(w, r, &req); err != nil || req.RefreshToken == "" {
			writeAuthError(w, http.StatusBadRequest, "refresh_token is required")
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		tokens, err := h.authSvc.RefreshSession(ctx, req.RefreshToken)
		if err != nil {
			status := http.StatusUnauthorized
			if err.Error() == "authentication is not configured" {
				status = http.StatusServiceUnavailable
			}
			writeAuthError(w, status, err.Error())
			return
		}

		writeTokenResponse(w, http.StatusOK, tokens.AccessToken, tokens.RefreshToken)
	}
}

func (h *AuthHandler) HandleLogout() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := r.Context().Value(services.UserContextKey).(services.SessionUser)
		if !ok {
			writeAuthError(w, http.StatusUnauthorized, "unauthorized")
			return
		}

		var req struct {
			RefreshToken string `json:"refresh_token"`
		}
		if err := decodeAuthRequest(w, r, &req); err != nil || req.RefreshToken == "" {
			writeAuthError(w, http.StatusBadRequest, "refresh_token is required")
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		if err := h.authSvc.LogoutSession(ctx, user.UserID, req.RefreshToken); err != nil {
			writeAuthError(w, http.StatusInternalServerError, "failed to end session")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"message": "session ended"})
	}
}

func (h *AuthHandler) HandleGetMe() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionUser, ok := r.Context().Value(services.UserContextKey).(services.SessionUser)
		if !ok {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"user_id":      sessionUser.UserID,
			"capabilities": sessionUser.Capabilities,
		})
	}
}

func writeTokenResponse(w http.ResponseWriter, status int, accessToken string, refreshToken string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"token_type":    "Bearer",
	})
}

func decodeAuthRequest(w http.ResponseWriter, r *http.Request, destination any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(destination); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("request must contain one JSON value")
	}
	return nil
}

func writeAuthError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}
