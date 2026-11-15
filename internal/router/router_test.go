package router

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	authservices "github.com/samuel-lynz/SEEKBACKEND/internal/auth/services"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func TestRouterAccessBoundaries(t *testing.T) {
	client, err := mongo.NewClient(options.Client().ApplyURI("mongodb://localhost:27017"))
	if err != nil {
		t.Fatalf("create Mongo client: %v", err)
	}
	tokenService, err := authservices.NewTokenService("router-access-test-secret-with-at-least-32-bytes", "router-access-test", time.Hour)
	if err != nil {
		t.Fatalf("create token service: %v", err)
	}
	token, err := tokenService.IssueToken(authservices.SessionUser{UserID: "user-without-capabilities"})
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}
	handler := NewRouter(RouterConfig{
		DB:                client.Database("router_access_test"),
		TokenService:      tokenService,
		PaystackSecretKey: "",
	})

	t.Run("health is public", func(t *testing.T) {
		request := httptest.NewRequest(http.MethodGet, "/health", nil)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("health returned %d: %s", response.Code, response.Body)
		}
	})

	t.Run("vendor capability is enforced", func(t *testing.T) {
		request := httptest.NewRequest(http.MethodGet, "/vendor/analytics/summary", nil)
		request.Header.Set("Authorization", "Bearer "+token)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusForbidden {
			t.Fatalf("vendor analytics returned %d, want forbidden: %s", response.Code, response.Body)
		}
	})

	t.Run("webhook is outside bearer auth", func(t *testing.T) {
		request := httptest.NewRequest(http.MethodPost, "/payments/webhooks/paystack", strings.NewReader(`{}`))
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusServiceUnavailable {
			t.Fatalf("unconfigured webhook returned %d, want provider configuration error: %s", response.Code, response.Body)
		}
	})

	t.Run("shipping calculation is public", func(t *testing.T) {
		request := httptest.NewRequest(http.MethodPost, "/shipping/calculate", strings.NewReader("{"))
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusBadRequest {
			t.Fatalf("unauthenticated shipping request returned %d, want payload validation: %s", response.Code, response.Body)
		}
	})
}
