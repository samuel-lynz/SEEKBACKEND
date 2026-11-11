package providers

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type PaystackProvider struct {
	SecretKey string
	Client    *http.Client
}

type InitResponse struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Data    struct {
		AuthorizationURL string `json:"authorization_url"`
		AccessCode       string `json:"access_code"`
		Reference        string `json:"reference"`
	} `json:"data"`
}

// NewPaystackProvider creates a new Paystack payment client.
func NewPaystackProvider(secretKey string) *PaystackProvider {
	return &PaystackProvider{
		SecretKey: secretKey,
		Client:    &http.Client{Timeout: 10 * time.Second},
	}
}

// InitializeTransaction initializes a GHS payment transaction (amount in pesewas minor units)
func (p *PaystackProvider) InitializeTransaction(email string, amountMinor int64, reference string, callbackURL string) (string, error) {
	url := "https://api.paystack.co/transaction/initialize"

	payload := map[string]any{
		"email":     email,
		"amount":    amountMinor, // GHS in minor units (pesewas)
		"currency":  "GHS",
		"reference": reference,
	}
	if callbackURL != "" {
		payload["callback_url"] = callbackURL
	}

	body, _ := json.Marshal(payload)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(body))
	if err != nil {
		return "", err
	}

	req.Header.Set("Authorization", "Bearer "+p.SecretKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.Client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var initResp InitResponse
	if err := json.NewDecoder(resp.Body).Decode(&initResp); err != nil {
		return "", err
	}

	if !initResp.Status {
		return "", fmt.Errorf("paystack initialization failed: %s", initResp.Message)
	}

	return initResp.Data.AuthorizationURL, nil
}

// VerifyWebhookSignature securely verifies incoming webhook signatures using HMAC-SHA512
func VerifyWebhookSignature(signature string, body []byte, secretKey string) bool {
	mac := hmac.New(sha512.New, []byte(secretKey))
	mac.Write(body)
	expectedSignature := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(signature), []byte(expectedSignature))
}
