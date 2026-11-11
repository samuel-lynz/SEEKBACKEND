package affiliates

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/samuel-lynz/SEEKBACKEND/internal/affiliates/repositories"
	"github.com/samuel-lynz/SEEKBACKEND/internal/affiliates/services"
	"go.mongodb.org/mongo-driver/mongo"
)

const attributionWindow = 7 * 24 * time.Hour

type attributionCookie struct {
	PromotionID string `json:"promotion_id"`
	ExpiresAt   int64  `json:"expires_at"`
}

// HandleReferralRedirect processes GET /r/{referral_code} requests.
func HandleReferralRedirect(db *mongo.Database, cookieSecret string) http.HandlerFunc {
	svc := services.NewAffiliateService(repositories.NewAffiliateRepository(db), db)
	return handleReferralRedirect(svc, cookieSecret)
}

func HandleReferralRedirectWithService(svc *services.AffiliateService, cookieSecret string) http.HandlerFunc {
	return handleReferralRedirect(svc, cookieSecret)
}

func handleReferralRedirect(svc *services.AffiliateService, cookieSecret string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		referralCode := r.PathValue("referral_code")
		if referralCode == "" {
			http.Error(w, `{"error":"invalid referral path"}`, http.StatusBadRequest)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()

		promotion, product, expiresAt, _, err := svc.ProcessReferralRedirect(ctx, referralCode)
		if err != nil {
			http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusNotFound)
			return
		}

		cookieValue, err := SignAttributionCookie(promotion.ID, expiresAt, cookieSecret)
		if err != nil {
			http.Error(w, `{"error":"failed to establish attribution"}`, http.StatusInternalServerError)
			return
		}

		http.SetCookie(w, &http.Cookie{
			Name:     "seek_attribution",
			Value:    cookieValue,
			Path:     "/",
			Expires:  expiresAt,
			MaxAge:   int(attributionWindow.Seconds()),
			HttpOnly: true,
			Secure:   true,
			SameSite: http.SameSiteLaxMode,
		})

		http.Redirect(w, r, "/products/"+product.ID, http.StatusFound)
	}
}

func SignAttributionCookie(promotionID string, expiresAt time.Time, secret string) (string, error) {
	if promotionID == "" || len(secret) < 32 || !expiresAt.After(time.Now()) {
		return "", fmt.Errorf("invalid attribution cookie parameters")
	}
	payload, err := json.Marshal(attributionCookie{PromotionID: promotionID, ExpiresAt: expiresAt.Unix()})
	if err != nil {
		return "", err
	}
	encodedPayload := base64.RawURLEncoding.EncodeToString(payload)
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(encodedPayload))
	signature := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return encodedPayload + "." + signature, nil
}

func VerifyAttributionCookie(value string, secret string, now time.Time) (string, bool) {
	if len(secret) < 32 {
		return "", false
	}
	encodedPayload, encodedSignature, ok := strings.Cut(value, ".")
	if !ok || encodedPayload == "" || encodedSignature == "" {
		return "", false
	}
	signature, err := base64.RawURLEncoding.DecodeString(encodedSignature)
	if err != nil {
		return "", false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(encodedPayload))
	if !hmac.Equal(signature, mac.Sum(nil)) {
		return "", false
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(encodedPayload)
	if err != nil {
		return "", false
	}
	var payload attributionCookie
	if err := json.Unmarshal(payloadBytes, &payload); err != nil || payload.PromotionID == "" || now.Unix() >= payload.ExpiresAt {
		return "", false
	}
	return payload.PromotionID, true
}
