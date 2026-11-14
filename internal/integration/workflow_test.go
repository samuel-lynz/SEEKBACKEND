package integration

import (
	"context"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/joho/godotenv"
	"github.com/samuel-lynz/SEEKBACKEND/internal/affiliates"
	"github.com/samuel-lynz/SEEKBACKEND/internal/analytics"
	"github.com/samuel-lynz/SEEKBACKEND/internal/auth"
	"github.com/samuel-lynz/SEEKBACKEND/internal/catalog"
	"github.com/samuel-lynz/SEEKBACKEND/internal/checkout"
	"github.com/samuel-lynz/SEEKBACKEND/internal/ledger"
	"github.com/samuel-lynz/SEEKBACKEND/internal/notifications"
	"github.com/samuel-lynz/SEEKBACKEND/internal/orders"
	"github.com/samuel-lynz/SEEKBACKEND/internal/payments"
	"github.com/samuel-lynz/SEEKBACKEND/internal/payments/providers"
	"github.com/samuel-lynz/SEEKBACKEND/internal/refunds"
	"github.com/samuel-lynz/SEEKBACKEND/internal/router"
	"github.com/samuel-lynz/SEEKBACKEND/internal/vendors"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestRouterPublicAuthRoutesDoNotRequireToken(t *testing.T) {
	db := integrationDatabase(t)
	tokenService, err := auth.NewTokenService("router-public-auth-test-secret-32-bytes", "router-auth-test", time.Hour)
	if err != nil {
		t.Fatalf("create token service: %v", err)
	}
	tokenService.SetSessionCollection(db.Collection("auth_sessions"))

	handler := router.NewRouter(router.RouterConfig{
		DB:           db,
		TokenService: tokenService,
	})

	registerReq := httptest.NewRequest(http.MethodPost, "/auth/register", strings.NewReader(`{"email":"router-public@example.test","password":"correct horse battery staple"}`))
	registerResp := httptest.NewRecorder()
	handler.ServeHTTP(registerResp, registerReq)
	if registerResp.Code != http.StatusCreated {
		t.Fatalf("register without token: expected %d, got %d: %s", http.StatusCreated, registerResp.Code, registerResp.Body)
	}

	meReq := httptest.NewRequest(http.MethodGet, "/me", nil)
	meResp := httptest.NewRecorder()
	handler.ServeHTTP(meResp, meReq)
	if meResp.Code != http.StatusUnauthorized {
		t.Fatalf("me without token: expected %d, got %d: %s", http.StatusUnauthorized, meResp.Code, meResp.Body)
	}
}

func TestMarketplaceWorkflowIntegration(t *testing.T) {
	db := integrationDatabase(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const (
		vendorID          = "vendor_workflow_test"
		vendorUserID      = "user_vendor_workflow_test"
		otherVendorID     = "vendor_other_workflow_test"
		otherVendorUserID = "user_other_vendor_workflow_test"
		customerID        = "user_customer_workflow_test"
		customerEmail     = "customer@example.test"
		jwtSecret         = "workflow-test-secret-with-at-least-32-bytes"
		jwtIssuer         = "workflow-test"
		paystackSecret    = "paystack-workflow-secret"
	)

	if _, err := db.Collection("vendors").InsertOne(ctx, bson.M{
		"_id": vendorID, "owner_user_id": vendorUserID,
	}); err != nil {
		t.Fatalf("seed vendor: %v", err)
	}
	if _, err := db.Collection("vendors").InsertOne(ctx, bson.M{
		"_id": otherVendorID, "owner_user_id": otherVendorUserID,
	}); err != nil {
		t.Fatalf("seed other vendor: %v", err)
	}
	if _, err := db.Collection("users").InsertOne(ctx, bson.M{
		"_id": customerID, "email": customerEmail,
	}); err != nil {
		t.Fatalf("seed customer: %v", err)
	}

	tokenService, err := auth.NewTokenService(jwtSecret, jwtIssuer, time.Hour)
	if err != nil {
		t.Fatalf("create token service: %v", err)
	}
	vendorToken, err := tokenService.IssueToken(auth.SessionUser{
		UserID: vendorUserID, Capabilities: []string{"vendor:manage", "vendor:read"},
	})
	if err != nil {
		t.Fatalf("issue vendor token: %v", err)
	}
	otherVendorToken, err := tokenService.IssueToken(auth.SessionUser{
		UserID: otherVendorUserID, Capabilities: []string{"vendor:manage"},
	})
	if err != nil {
		t.Fatalf("issue other vendor token: %v", err)
	}
	affiliateToken, err := tokenService.IssueToken(auth.SessionUser{UserID: "user_affiliate_workflow_test"})
	if err != nil {
		t.Fatalf("issue affiliate token: %v", err)
	}
	adminToken, err := tokenService.IssueToken(auth.SessionUser{
		UserID: "user_admin_workflow_test", Capabilities: []string{"admin:super"},
	})
	if err != nil {
		t.Fatalf("issue admin token: %v", err)
	}
	customerToken, err := tokenService.IssueToken(auth.SessionUser{UserID: customerID})
	if err != nil {
		t.Fatalf("issue customer token: %v", err)
	}

	var paystackAmount int64
	paystackInitCount := 0
	allocationPresentBeforePaystack := false
	paystack := providers.NewPaystackProvider("paystack-test-key")
	paystack.Client = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		paystackInitCount++
		if req.Method != http.MethodPost || req.URL.Host != "api.paystack.co" {
			return nil, fmt.Errorf("unexpected Paystack request: %s %s", req.Method, req.URL)
		}
		if req.Header.Get("Authorization") != "Bearer paystack-test-key" {
			return nil, fmt.Errorf("Paystack authorization header missing")
		}
		var payload struct {
			Email     string `json:"email"`
			Amount    int64  `json:"amount"`
			Currency  string `json:"currency"`
			Reference string `json:"reference"`
		}
		if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
			return nil, fmt.Errorf("decode Paystack request: %w", err)
		}
		if payload.Email != customerEmail || payload.Currency != "GHS" || payload.Reference == "" {
			return nil, fmt.Errorf("unexpected Paystack payload: %+v", payload)
		}
		var allocation ledger.OrderAllocation
		if err := db.Collection("ledger_allocations").FindOne(context.Background(), bson.M{
			"payment_reference": payload.Reference,
		}).Decode(&allocation); err != nil {
			return nil, fmt.Errorf("allocation must be persisted before Paystack initialization: %w", err)
		}
		if allocation.Status != "pending_payment" || len(allocation.Lines) != 1 ||
			allocation.Lines[0].PlatformFeeMinor != 1500 ||
			allocation.Lines[0].AffiliateCommissionMinor != 2700 ||
			allocation.Lines[0].VendorPayableMinor != 10800 {
			return nil, fmt.Errorf("unexpected prepayment allocation snapshot: %+v", allocation)
		}
		allocationPresentBeforePaystack = true
		paystackAmount = payload.Amount
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader(`{"status":true,"message":"success","data":{"authorization_url":"https://checkout.paystack.test/authorize","access_code":"test_access","reference":"test_reference"}}`)),
		}, nil
	})}

	mux := http.NewServeMux()
	mux.Handle("POST /vendor/products", tokenService.Middleware(auth.RequireCapability(
		"vendor:manage", catalog.HandleCreateProduct(db),
	)))
	mux.Handle("POST /vendor/products/{id}/publish", tokenService.Middleware(auth.RequireCapability(
		"vendor:manage", vendors.HandlePublishProduct(db),
	)))
	mux.Handle("POST /vendor/orders/{id}/fulfilment", tokenService.Middleware(auth.RequireCapability(
		"vendor:manage", orders.HandleVendorFulfilment(db),
	)))
	mux.Handle("GET /vendor/orders", tokenService.Middleware(auth.RequireCapability(
		"vendor:manage", orders.HandleGetVendorOrders(db),
	)))
	mux.Handle("GET /vendor/analytics/summary", tokenService.Middleware(auth.RequireCapability(
		"vendor:read", analytics.HandleVendorAnalyticsSummary(db),
	)))
	mux.Handle("GET /admin/analytics/overview", tokenService.Middleware(auth.RequireCapability(
		"admin:super", analytics.HandleAdminOverviewAnalytics(db),
	)))
	mux.Handle("POST /admin/affiliate-products/{id}/approve", tokenService.Middleware(auth.RequireCapability(
		"admin:super", affiliates.HandleApprovePromotion(db),
	)))
	mux.HandleFunc("GET /r/{referral_code}", affiliates.HandleReferralRedirect(db, jwtSecret))
	mux.Handle("GET /affiliate/balance", tokenService.Middleware(affiliates.HandleGetAffiliateBalance(db)))
	mux.Handle("GET /affiliate/commissions", tokenService.Middleware(affiliates.HandleGetAffiliateCommissions(db)))
	mux.HandleFunc("GET /products", vendors.HandleBrowseProducts(db))
	mux.HandleFunc("POST /checkout/quote", checkout.HandleCheckoutQuote(db))
	mux.Handle("POST /orders", tokenService.Middleware(orders.HandleCreateOrder(db, jwtSecret)))
	mux.Handle("GET /orders/{id}", tokenService.Middleware(orders.HandleGetOrder(db)))
	mux.Handle("POST /orders/{id}/cancel", tokenService.Middleware(orders.HandleCancelOrder(db)))
	mux.Handle("POST /orders/{id}/refund-requests", tokenService.Middleware(refunds.HandleRequestRefund(db)))
	mux.Handle("POST /payments/initialize", tokenService.Middleware(payments.HandleInitializePayment(
		db, paystack, (*notifications.NotificationService)(nil), "",
	)))
	mux.HandleFunc("POST /payments/webhooks/{provider}", payments.HandleProviderWebhook(db, paystackSecret))

	request := func(method string, path string, body string, token string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, req)
		return response
	}

	productResponse := request(http.MethodPost, "/vendor/products", `{
		"name":"Workflow Test Product",
		"price_minor":15000,
		"currency":"GHS",
		"affiliate":{"enabled":true,"mode":"open","commission_type":"percentage","commission_value_bps":2000},
		"inventory":{"tracked":true,"available":5}
	}`, vendorToken)
	if productResponse.Code != http.StatusCreated {
		t.Fatalf("create product: expected %d, got %d: %s", http.StatusCreated, productResponse.Code, productResponse.Body)
	}
	var product catalog.Product
	if err := json.Unmarshal(productResponse.Body.Bytes(), &product); err != nil {
		t.Fatalf("decode created product: %v", err)
	}
	if product.ID == "" || product.VendorID != vendorID || product.Status != "draft" {
		t.Fatalf("created product has unexpected fields: %+v", product)
	}
	if _, err := db.Collection("affiliate_products").InsertOne(ctx, affiliates.AffiliateProduct{
		ID: "promo_workflow_test", UserID: "user_affiliate_workflow_test", ProductID: product.ID,
		VendorID: vendorID, PromotionStatus: "pending", ReferralCode: "ref_workflow_test", CreatedAt: time.Now().UTC(),
	}); err != nil {
		t.Fatalf("seed active affiliate promotion: %v", err)
	}
	otherVendorPublish := request(http.MethodPost, "/vendor/products/"+product.ID+"/publish", "", otherVendorToken)
	if otherVendorPublish.Code != http.StatusNotFound {
		t.Fatalf("other vendor publishing product: expected %d, got %d: %s", http.StatusNotFound, otherVendorPublish.Code, otherVendorPublish.Body)
	}
	publishResponse := request(http.MethodPost, "/vendor/products/"+product.ID+"/publish", "", vendorToken)
	if publishResponse.Code != http.StatusOK {
		t.Fatalf("publish product: expected %d, got %d: %s", http.StatusOK, publishResponse.Code, publishResponse.Body)
	}
	approvePromotion := request(http.MethodPost, "/admin/affiliate-products/promo_workflow_test/approve", "", adminToken)
	if approvePromotion.Code != http.StatusOK {
		t.Fatalf("approve affiliate promotion: expected %d, got %d: %s", http.StatusOK, approvePromotion.Code, approvePromotion.Body)
	}
	var approvedPromotion affiliates.AffiliateProduct
	if err := db.Collection("affiliate_products").FindOne(ctx, bson.M{"_id": "promo_workflow_test"}).Decode(&approvedPromotion); err != nil {
		t.Fatalf("read approved promotion: %v", err)
	}
	if approvedPromotion.PromotionStatus != "active" || approvedPromotion.ReferralCode != "ref_workflow_test" {
		t.Fatalf("promotion approval persisted unexpected state: %+v", approvedPromotion)
	}
	referralRequest := httptest.NewRequest(http.MethodGet, "/r/ref_workflow_test", nil)
	referralResponse := httptest.NewRecorder()
	mux.ServeHTTP(referralResponse, referralRequest)
	if referralResponse.Code != http.StatusFound {
		t.Fatalf("visit affiliate referral: expected %d, got %d: %s", http.StatusFound, referralResponse.Code, referralResponse.Body)
	}
	attributionCookie := ""
	for _, cookie := range referralResponse.Result().Cookies() {
		if cookie.Name == "seek_attribution" {
			attributionCookie = cookie.Value
		}
	}
	if attributionCookie == "" {
		t.Fatal("referral redirect did not set a signed attribution cookie")
	}

	browseResponse := request(http.MethodGet, "/products", "", "")
	if browseResponse.Code != http.StatusOK {
		t.Fatalf("browse products: expected %d, got %d: %s", http.StatusOK, browseResponse.Code, browseResponse.Body)
	}
	var visibleProducts []catalog.Product
	if err := json.Unmarshal(browseResponse.Body.Bytes(), &visibleProducts); err != nil {
		t.Fatalf("decode product catalog: %v", err)
	}
	if len(visibleProducts) != 1 || visibleProducts[0].ID != product.ID || visibleProducts[0].Status != "active" {
		t.Fatalf("published product missing from catalog: %+v", visibleProducts)
	}

	quoteResponse := request(http.MethodPost, "/checkout/quote", `{"items":[{"product_id":"`+product.ID+`","quantity":1}]}`, "")
	if quoteResponse.Code != http.StatusOK {
		t.Fatalf("checkout quote: expected %d, got %d: %s", http.StatusOK, quoteResponse.Code, quoteResponse.Body)
	}
	var quote struct {
		TotalMinor int64  `json:"total_minor"`
		Currency   string `json:"currency"`
	}
	if err := json.Unmarshal(quoteResponse.Body.Bytes(), &quote); err != nil {
		t.Fatalf("decode checkout quote: %v", err)
	}
	if quote.TotalMinor != 16500 || quote.Currency != "GHS" {
		t.Fatalf("checkout quote has invalid total or currency: %+v", quote)
	}

	orderRequest := httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader(`{"items":[{"product_id":"`+product.ID+`","quantity":1}],"idempotency_key":"workflow-order-1"}`))
	orderRequest.Header.Set("Authorization", "Bearer "+customerToken)
	orderRequest.AddCookie(&http.Cookie{Name: "seek_attribution", Value: attributionCookie})
	orderResponse := httptest.NewRecorder()
	mux.ServeHTTP(orderResponse, orderRequest)
	if orderResponse.Code != http.StatusCreated {
		t.Fatalf("create order: expected %d, got %d: %s", http.StatusCreated, orderResponse.Code, orderResponse.Body)
	}
	var orderResult struct {
		OrderID string `json:"order_id"`
		Status  string `json:"status"`
	}
	if err := json.Unmarshal(orderResponse.Body.Bytes(), &orderResult); err != nil {
		t.Fatalf("decode created order: %v", err)
	}
	if orderResult.OrderID == "" || orderResult.Status != "pending_payment" {
		t.Fatalf("created order has unexpected response: %+v", orderResult)
	}

	orderRead := request(http.MethodGet, "/orders/"+orderResult.OrderID, "", customerToken)
	if orderRead.Code != http.StatusOK {
		t.Fatalf("read own order: expected %d, got %d: %s", http.StatusOK, orderRead.Code, orderRead.Body)
	}

	var persistedOrder orders.Order
	if err := db.Collection("orders").FindOne(ctx, bson.M{"_id": orderResult.OrderID}).Decode(&persistedOrder); err != nil {
		t.Fatalf("read persisted order: %v", err)
	}
	if persistedOrder.TotalAmountMinor != quote.TotalMinor || len(persistedOrder.Items) != 1 || persistedOrder.Items[0].Quantity != 1 || persistedOrder.Items[0].AffiliateUserID != "user_affiliate_workflow_test" || persistedOrder.Items[0].AffiliateCommissionMinor != 2700 {
		t.Fatalf("order does not contain the checkout quote: %+v", persistedOrder)
	}
	duplicateOrder := request(http.MethodPost, "/orders", `{"items":[{"product_id":"`+product.ID+`","quantity":1}],"idempotency_key":"workflow-order-1"}`, customerToken)
	if duplicateOrder.Code != http.StatusOK {
		t.Fatalf("duplicate order request: expected %d, got %d: %s", http.StatusOK, duplicateOrder.Code, duplicateOrder.Body)
	}
	var duplicateResult struct {
		OrderID string `json:"order_id"`
	}
	if err := json.Unmarshal(duplicateOrder.Body.Bytes(), &duplicateResult); err != nil {
		t.Fatalf("decode duplicate order response: %v", err)
	}
	if duplicateResult.OrderID != orderResult.OrderID {
		t.Fatalf("duplicate request returned order %q, want %q", duplicateResult.OrderID, orderResult.OrderID)
	}
	conflictingOrder := request(http.MethodPost, "/orders", `{"items":[{"product_id":"`+product.ID+`","quantity":2}],"idempotency_key":"workflow-order-1"}`, customerToken)
	if conflictingOrder.Code != http.StatusConflict {
		t.Fatalf("reused idempotency key with changed cart: expected %d, got %d: %s", http.StatusConflict, conflictingOrder.Code, conflictingOrder.Body)
	}
	var productAfterOrder catalog.Product
	if err := db.Collection("products").FindOne(ctx, bson.M{"id": product.ID}).Decode(&productAfterOrder); err != nil {
		t.Fatalf("read product inventory after order: %v", err)
	}
	if productAfterOrder.Inventory.Available != 4 {
		t.Fatalf("order retry reserved stock more than once, available=%d want 4", productAfterOrder.Inventory.Available)
	}

	paymentResponse := request(http.MethodPost, "/payments/initialize", `{"order_id":"`+orderResult.OrderID+`","provider":"paystack","idempotency_key":"workflow-payment-1"}`, customerToken)
	if paymentResponse.Code != http.StatusOK {
		t.Fatalf("initialize payment: expected %d, got %d: %s", http.StatusOK, paymentResponse.Code, paymentResponse.Body)
	}
	if paystackAmount != quote.TotalMinor {
		t.Fatalf("Paystack amount: expected %d, got %d", quote.TotalMinor, paystackAmount)
	}
	var paymentResult struct {
		AuthorizationURL string `json:"authorization_url"`
		Reference        string `json:"reference"`
		AllocationID     string `json:"allocation_id"`
	}
	if err := json.Unmarshal(paymentResponse.Body.Bytes(), &paymentResult); err != nil {
		t.Fatalf("decode payment response: %v", err)
	}
	if paymentResult.AuthorizationURL != "https://checkout.paystack.test/authorize" || paymentResult.Reference == "" || paymentResult.AllocationID != orderResult.OrderID {
		t.Fatalf("payment response has unexpected values: %+v", paymentResult)
	}
	if !allocationPresentBeforePaystack {
		t.Fatal("payment provider was called before allocation snapshot was persisted")
	}
	var preparedAllocation ledger.OrderAllocation
	if err := db.Collection("ledger_allocations").FindOne(ctx, bson.M{"_id": orderResult.OrderID}).Decode(&preparedAllocation); err != nil {
		t.Fatalf("read prepayment allocation snapshot: %v", err)
	}
	if preparedAllocation.Status != "pending_payment" || preparedAllocation.PaymentReference != paymentResult.Reference {
		t.Fatalf("unexpected prepayment allocation state: %+v", preparedAllocation)
	}
	duplicatePayment := request(http.MethodPost, "/payments/initialize", `{"order_id":"`+orderResult.OrderID+`","provider":"paystack","idempotency_key":"workflow-payment-1"}`, customerToken)
	if duplicatePayment.Code != http.StatusOK {
		t.Fatalf("duplicate payment initialization: expected %d, got %d: %s", http.StatusOK, duplicatePayment.Code, duplicatePayment.Body)
	}
	if paystackInitCount != 1 {
		t.Fatalf("duplicate payment initialization called provider %d times, want 1", paystackInitCount)
	}

	eventBody := []byte(`{"event":"charge.success","data":{"reference":"` + paymentResult.Reference + `","amount":16500,"currency":"GHS","status":"success"}}`)
	mac := hmac.New(sha512.New, []byte(paystackSecret))
	_, _ = mac.Write(eventBody)
	webhookSignature := hex.EncodeToString(mac.Sum(nil))
	badWebhook := request(http.MethodPost, "/payments/webhooks/paystack", string(eventBody), "")
	if badWebhook.Code != http.StatusUnauthorized {
		t.Fatalf("unsigned webhook: expected %d, got %d: %s", http.StatusUnauthorized, badWebhook.Code, badWebhook.Body)
	}

	validWebhookRequest := httptest.NewRequest(http.MethodPost, "/payments/webhooks/paystack", strings.NewReader(string(eventBody)))
	validWebhookRequest.Header.Set("x-paystack-signature", webhookSignature)
	validWebhookResponse := httptest.NewRecorder()
	mux.ServeHTTP(validWebhookResponse, validWebhookRequest)
	if validWebhookResponse.Code != http.StatusOK {
		t.Fatalf("signed webhook: expected %d, got %d: %s", http.StatusOK, validWebhookResponse.Code, validWebhookResponse.Body)
	}
	var paidOrder orders.Order
	if err := db.Collection("orders").FindOne(ctx, bson.M{"_id": orderResult.OrderID}).Decode(&paidOrder); err != nil {
		t.Fatalf("read paid order: %v", err)
	}
	if paidOrder.PaymentState != "paid" || paidOrder.OrderState != "confirmed" {
		t.Fatalf("successful webhook did not confirm order: %+v", paidOrder)
	}
	if err := db.Collection("ledger_allocations").FindOne(ctx, bson.M{"_id": orderResult.OrderID}).Decode(&preparedAllocation); err != nil {
		t.Fatalf("read captured allocation snapshot: %v", err)
	}
	if preparedAllocation.Status != "captured" {
		t.Fatalf("allocation state after verified capture = %q, want captured", preparedAllocation.Status)
	}
	var paidVendorOrder orders.VendorOrder
	if err := db.Collection("vendor_orders").FindOne(ctx, bson.M{"parent_order_id": orderResult.OrderID, "vendor_id": vendorID}).Decode(&paidVendorOrder); err != nil {
		t.Fatalf("read generated vendor order: %v", err)
	}
	if paidVendorOrder.PaymentState != "paid" || paidVendorOrder.SubtotalMinor != 15000 {
		t.Fatalf("payment did not activate correctly priced vendor order: %+v", paidVendorOrder)
	}
	var affiliateBalance struct {
		PendingMinor   int64 `json:"pending_balance_minor"`
		AvailableMinor int64 `json:"available_balance_minor"`
	}
	affiliateBalanceResponse := request(http.MethodGet, "/affiliate/balance", "", affiliateToken)
	if affiliateBalanceResponse.Code != http.StatusOK {
		t.Fatalf("affiliate balance after payment: expected %d, got %d: %s", http.StatusOK, affiliateBalanceResponse.Code, affiliateBalanceResponse.Body)
	}
	if err := json.Unmarshal(affiliateBalanceResponse.Body.Bytes(), &affiliateBalance); err != nil {
		t.Fatalf("decode pending affiliate balance: %v", err)
	}
	if affiliateBalance.PendingMinor != 2700 || affiliateBalance.AvailableMinor != 0 {
		t.Fatalf("affiliate balance after payment = %+v, want pending 2700 and available 0", affiliateBalance)
	}
	if len(paidVendorOrder.Items) != 1 || paidVendorOrder.Items[0].AffiliateCommissionMinor != 2700 {
		t.Fatalf("vendor order lost affiliate commission snapshot: %+v", paidVendorOrder)
	}
	ledgerExpectations := []struct {
		account   string
		direction string
		amount    int64
	}{
		{account: "liability:vendor_pending:" + vendorID, direction: "credit", amount: 10800},
		{account: "liability:affiliate_pending:user_affiliate_workflow_test", direction: "credit", amount: 2700},
		{account: "revenue:platform_fee", direction: "credit", amount: 1500},
		{account: "liability:shipping_collected", direction: "credit", amount: 1500},
	}
	for _, expected := range ledgerExpectations {
		var entry bson.M
		if err := db.Collection("ledger_transactions").FindOne(ctx, bson.M{
			"reference": paymentResult.Reference, "account": expected.account, "direction": expected.direction,
		}).Decode(&entry); err != nil {
			t.Fatalf("find payment allocation %s: %v", expected.account, err)
		}
		if entry["amount"] != expected.amount {
			t.Fatalf("allocation %s amount = %v, want %d", expected.account, entry["amount"], expected.amount)
		}
	}
	otherVendorFulfilment := request(http.MethodPost, "/vendor/orders/"+paidVendorOrder.ID+"/fulfilment", `{"fulfilment_status":"fulfilled"}`, otherVendorToken)
	if otherVendorFulfilment.Code != http.StatusNotFound {
		t.Fatalf("other vendor updating fulfilment: expected %d, got %d: %s", http.StatusNotFound, otherVendorFulfilment.Code, otherVendorFulfilment.Body)
	}
	analyticsResponse := request(http.MethodGet, "/vendor/analytics/summary", "", vendorToken)
	if analyticsResponse.Code != http.StatusOK {
		t.Fatalf("vendor analytics: expected %d, got %d: %s", http.StatusOK, analyticsResponse.Code, analyticsResponse.Body)
	}
	var vendorSummary struct {
		GrossSalesMinor int64 `json:"gross_sales_minor"`
	}
	if err := json.Unmarshal(analyticsResponse.Body.Bytes(), &vendorSummary); err != nil {
		t.Fatalf("decode vendor analytics: %v", err)
	}
	if vendorSummary.GrossSalesMinor != 15000 {
		t.Fatalf("vendor analytics gross sales = %d, want 15000", vendorSummary.GrossSalesMinor)
	}
	adminAnalytics := request(http.MethodGet, "/admin/analytics/overview", "", adminToken)
	if adminAnalytics.Code != http.StatusOK {
		t.Fatalf("admin analytics: expected %d, got %d: %s", http.StatusOK, adminAnalytics.Code, adminAnalytics.Body)
	}
	var adminSummary struct {
		GlobalGMVMinor int64 `json:"global_gmv_minor"`
	}
	if err := json.Unmarshal(adminAnalytics.Body.Bytes(), &adminSummary); err != nil {
		t.Fatalf("decode admin analytics: %v", err)
	}
	if adminSummary.GlobalGMVMinor != 16500 {
		t.Fatalf("platform GMV = %d, want 16500 from paid orders only", adminSummary.GlobalGMVMinor)
	}
	duplicateWebhookRequest := httptest.NewRequest(http.MethodPost, "/payments/webhooks/paystack", strings.NewReader(string(eventBody)))
	duplicateWebhookRequest.Header.Set("x-paystack-signature", webhookSignature)
	duplicateWebhookResponse := httptest.NewRecorder()
	mux.ServeHTTP(duplicateWebhookResponse, duplicateWebhookRequest)
	if duplicateWebhookResponse.Code != http.StatusOK {
		t.Fatalf("duplicate webhook: expected %d, got %d: %s", http.StatusOK, duplicateWebhookResponse.Code, duplicateWebhookResponse.Body)
	}
	otherUserRefund := request(http.MethodPost, "/orders/"+orderResult.OrderID+"/refund-requests", `{"item_id":"`+product.ID+`","requested_amount":1000,"reason":"damaged"}`, vendorToken)
	if otherUserRefund.Code != http.StatusNotFound {
		t.Fatalf("other user requesting refund: expected %d, got %d: %s", http.StatusNotFound, otherUserRefund.Code, otherUserRefund.Body)
	}
	validRefund := request(http.MethodPost, "/orders/"+orderResult.OrderID+"/refund-requests", `{"item_id":"`+product.ID+`","requested_amount":1000,"reason":"damaged"}`, customerToken)
	if validRefund.Code != http.StatusCreated {
		t.Fatalf("valid refund request: expected %d, got %d: %s", http.StatusCreated, validRefund.Code, validRefund.Body)
	}
	excessRefund := request(http.MethodPost, "/orders/"+orderResult.OrderID+"/refund-requests", `{"item_id":"`+product.ID+`","requested_amount":15501,"reason":"additional damage"}`, customerToken)
	if excessRefund.Code != http.StatusUnprocessableEntity {
		t.Fatalf("excess refund request: expected %d, got %d: %s", http.StatusUnprocessableEntity, excessRefund.Code, excessRefund.Body)
	}

	cancelOrderResponse := request(http.MethodPost, "/orders", `{"items":[{"product_id":"`+product.ID+`","quantity":1}],"idempotency_key":"workflow-cancel-order-1"}`, customerToken)
	if cancelOrderResponse.Code != http.StatusCreated {
		t.Fatalf("create cancellable order: expected %d, got %d: %s", http.StatusCreated, cancelOrderResponse.Code, cancelOrderResponse.Body)
	}
	var cancelOrderResult struct {
		OrderID string `json:"order_id"`
	}
	if err := json.Unmarshal(cancelOrderResponse.Body.Bytes(), &cancelOrderResult); err != nil {
		t.Fatalf("decode cancellable order: %v", err)
	}
	unauthorizedCancel := request(http.MethodPost, "/orders/"+cancelOrderResult.OrderID+"/cancel", "", vendorToken)
	if unauthorizedCancel.Code != http.StatusNotFound {
		t.Fatalf("cancel another user's order: expected %d, got %d: %s", http.StatusNotFound, unauthorizedCancel.Code, unauthorizedCancel.Body)
	}
	cancelResponse := request(http.MethodPost, "/orders/"+cancelOrderResult.OrderID+"/cancel", "", customerToken)
	if cancelResponse.Code != http.StatusOK {
		t.Fatalf("cancel pending order: expected %d, got %d: %s", http.StatusOK, cancelResponse.Code, cancelResponse.Body)
	}
	var cancelledOrder orders.Order
	if err := db.Collection("orders").FindOne(ctx, bson.M{"_id": cancelOrderResult.OrderID}).Decode(&cancelledOrder); err != nil {
		t.Fatalf("load cancelled order: %v", err)
	}
	if cancelledOrder.OrderState != "cancelled" {
		t.Fatalf("expected cancelled order state, got %q", cancelledOrder.OrderState)
	}
	if err := db.Collection("products").FindOne(ctx, bson.M{"id": product.ID}).Decode(&productAfterOrder); err != nil {
		t.Fatalf("read product inventory after cancellation: %v", err)
	}
	if productAfterOrder.Inventory.Available != 4 {
		t.Fatalf("cancellation did not restore reserved inventory, available=%d want 4", productAfterOrder.Inventory.Available)
	}
	vendorFulfilment := request(http.MethodPost, "/vendor/orders/"+paidVendorOrder.ID+"/fulfilment", `{"fulfilment_status":"fulfilled"}`, vendorToken)
	if vendorFulfilment.Code != http.StatusOK {
		t.Fatalf("vendor updating own fulfilment: expected %d, got %d: %s", http.StatusOK, vendorFulfilment.Code, vendorFulfilment.Body)
	}
	affiliateBalanceResponse = request(http.MethodGet, "/affiliate/balance", "", affiliateToken)
	if err := json.Unmarshal(affiliateBalanceResponse.Body.Bytes(), &affiliateBalance); err != nil {
		t.Fatalf("decode available affiliate balance: %v", err)
	}
	if affiliateBalance.PendingMinor != 0 || affiliateBalance.AvailableMinor != 2700 {
		t.Fatalf("affiliate balance after fulfilment = %+v, want pending 0 and available 2700", affiliateBalance)
	}
	commissionResponse := request(http.MethodGet, "/affiliate/commissions", "", affiliateToken)
	if commissionResponse.Code != http.StatusOK || !strings.Contains(commissionResponse.Body.String(), `"status":"available"`) {
		t.Fatalf("affiliate commission history did not show available commission: %d %s", commissionResponse.Code, commissionResponse.Body)
	}
	var releasedEntry bson.M
	if err := db.Collection("ledger_transactions").FindOne(ctx, bson.M{
		"reference": paidVendorOrder.ID,
		"account":   "liability:vendor_available:" + vendorID,
	}).Decode(&releasedEntry); err != nil {
		t.Fatalf("read vendor release ledger entry: %v", err)
	}
	if releasedEntry["amount"] != int64(10800) || releasedEntry["direction"] != "credit" {
		t.Fatalf("unexpected vendor release entry: %+v", releasedEntry)
	}
	var affiliateRelease bson.M
	if err := db.Collection("ledger_transactions").FindOne(ctx, bson.M{
		"reference": paidVendorOrder.ID,
		"account":   "liability:affiliate_available:user_affiliate_workflow_test",
	}).Decode(&affiliateRelease); err != nil {
		t.Fatalf("read affiliate release ledger entry: %v", err)
	}
	if affiliateRelease["amount"] != int64(2700) || affiliateRelease["direction"] != "credit" {
		t.Fatalf("unexpected affiliate release entry: %+v", affiliateRelease)
	}
}

func TestAuthenticationLifecycleIntegration(t *testing.T) {
	db := integrationDatabase(t)
	tokenService, err := auth.NewTokenService("auth-lifecycle-test-secret-at-least-32-bytes", "auth-lifecycle-test", time.Hour)
	if err != nil {
		t.Fatalf("create token service: %v", err)
	}
	tokenService.SetSessionCollection(db.Collection("auth_sessions"))
	mux := http.NewServeMux()
	mux.HandleFunc("POST /auth/register", auth.HandleRegister(db))
	mux.HandleFunc("POST /auth/login", auth.HandleLogin(db, tokenService))
	mux.HandleFunc("POST /auth/refresh", auth.HandleRefresh(db, tokenService))
	mux.Handle("POST /auth/logout", tokenService.Middleware(auth.HandleLogout(db)))
	mux.Handle("GET /me", tokenService.Middleware(auth.HandleGetMe(db)))

	request := func(method string, path string, body string, accessToken string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if accessToken != "" {
			req.Header.Set("Authorization", "Bearer "+accessToken)
		}
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, req)
		return response
	}

	register := request(http.MethodPost, "/auth/register", `{"email":" AuthUser@example.test ","password":"correct horse battery staple"}`, "")
	if register.Code != http.StatusCreated {
		t.Fatalf("register: expected %d, got %d: %s", http.StatusCreated, register.Code, register.Body)
	}
	wrongPassword := request(http.MethodPost, "/auth/login", `{"email":"authuser@example.test","password":"wrong password"}`, "")
	if wrongPassword.Code != http.StatusUnauthorized {
		t.Fatalf("invalid login: expected %d, got %d: %s", http.StatusUnauthorized, wrongPassword.Code, wrongPassword.Body)
	}
	login := request(http.MethodPost, "/auth/login", `{"email":"authuser@example.test","password":"correct horse battery staple"}`, "")
	if login.Code != http.StatusOK {
		t.Fatalf("login: expected %d, got %d: %s", http.StatusOK, login.Code, login.Body)
	}
	var firstTokens struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.Unmarshal(login.Body.Bytes(), &firstTokens); err != nil || firstTokens.AccessToken == "" || firstTokens.RefreshToken == "" {
		t.Fatalf("login returned invalid tokens: %+v, error: %v", firstTokens, err)
	}
	me := request(http.MethodGet, "/me", "", firstTokens.AccessToken)
	if me.Code != http.StatusOK {
		t.Fatalf("access token middleware: expected %d, got %d: %s", http.StatusOK, me.Code, me.Body)
	}

	refresh := request(http.MethodPost, "/auth/refresh", `{"refresh_token":"`+firstTokens.RefreshToken+`"}`, "")
	if refresh.Code != http.StatusOK {
		t.Fatalf("refresh: expected %d, got %d: %s", http.StatusOK, refresh.Code, refresh.Body)
	}
	var rotatedTokens struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.Unmarshal(refresh.Body.Bytes(), &rotatedTokens); err != nil || rotatedTokens.RefreshToken == "" || rotatedTokens.RefreshToken == firstTokens.RefreshToken {
		t.Fatalf("refresh did not rotate token: %+v, error: %v", rotatedTokens, err)
	}
	replay := request(http.MethodPost, "/auth/refresh", `{"refresh_token":"`+firstTokens.RefreshToken+`"}`, "")
	if replay.Code != http.StatusUnauthorized {
		t.Fatalf("refresh replay: expected %d, got %d: %s", http.StatusUnauthorized, replay.Code, replay.Body)
	}
	logout := request(http.MethodPost, "/auth/logout", `{"refresh_token":"`+rotatedTokens.RefreshToken+`"}`, rotatedTokens.AccessToken)
	if logout.Code != http.StatusOK {
		t.Fatalf("logout: expected %d, got %d: %s", http.StatusOK, logout.Code, logout.Body)
	}
	afterLogout := request(http.MethodPost, "/auth/refresh", `{"refresh_token":"`+rotatedTokens.RefreshToken+`"}`, "")
	if afterLogout.Code != http.StatusUnauthorized {
		t.Fatalf("refresh after logout: expected %d, got %d: %s", http.StatusUnauthorized, afterLogout.Code, afterLogout.Body)
	}
	accessAfterLogout := request(http.MethodGet, "/me", "", rotatedTokens.AccessToken)
	if accessAfterLogout.Code != http.StatusUnauthorized {
		t.Fatalf("access token after logout: expected %d, got %d: %s", http.StatusUnauthorized, accessAfterLogout.Code, accessAfterLogout.Body)
	}
}

func integrationDatabase(t *testing.T) *mongo.Database {
	t.Helper()

	_, sourceFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve integration test source path")
	}
	projectRoot := filepath.Clean(filepath.Join(filepath.Dir(sourceFile), "..", ".."))
	envPath := filepath.Join(projectRoot, ".env")
	if err := godotenv.Load(envPath); err != nil && !os.IsNotExist(err) {
		t.Fatalf("load project environment file: %v", err)
	}

	mongoURI := os.Getenv("MONGODB_URI")
	if mongoURI == "" {
		mongoURI = "mongodb://localhost:27017/?replicaSet=rs0"
	}

	connectCtx, cancelConnect := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelConnect()
	client, err := mongo.Connect(connectCtx, options.Client().ApplyURI(mongoURI))
	if err != nil {
		t.Skipf("MongoDB unavailable; skipping workflow integration test: %v", err)
	}
	if err := client.Ping(connectCtx, nil); err != nil {
		_ = client.Disconnect(context.Background())
		t.Skipf("MongoDB unavailable; skipping workflow integration test: %v", err)
	}

	db := client.Database(fmt.Sprintf("seek_workflow_test_%d", time.Now().UnixNano()))
	t.Cleanup(func() {
		cleanupCtx, cancelCleanup := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancelCleanup()
		if err := db.Drop(cleanupCtx); err != nil {
			t.Errorf("drop workflow test database: %v", err)
		}
		if err := client.Disconnect(cleanupCtx); err != nil {
			t.Errorf("disconnect workflow test MongoDB client: %v", err)
		}
	})
	return db
}
