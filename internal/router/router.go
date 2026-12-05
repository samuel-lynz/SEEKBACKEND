package router

import (
	"encoding/json"
	"net/http"

	adminhandlers "github.com/samuel-lynz/SEEKBACKEND/internal/admin/handlers"
	adminrepos "github.com/samuel-lynz/SEEKBACKEND/internal/admin/repositories"
	adminsvcs "github.com/samuel-lynz/SEEKBACKEND/internal/admin/services"
	affiliateapi "github.com/samuel-lynz/SEEKBACKEND/internal/affiliates"
	affiliatehandlers "github.com/samuel-lynz/SEEKBACKEND/internal/affiliates/handlers"
	affiliaterepos "github.com/samuel-lynz/SEEKBACKEND/internal/affiliates/repositories"
	affiliatesvcs "github.com/samuel-lynz/SEEKBACKEND/internal/affiliates/services"
	analyticshandlers "github.com/samuel-lynz/SEEKBACKEND/internal/analytics/handlers"
	analyticsrepos "github.com/samuel-lynz/SEEKBACKEND/internal/analytics/repositories"
	analyticssvcs "github.com/samuel-lynz/SEEKBACKEND/internal/analytics/services"
	"github.com/samuel-lynz/SEEKBACKEND/internal/auth"
	authhandlers "github.com/samuel-lynz/SEEKBACKEND/internal/auth/handlers"
	authrepos "github.com/samuel-lynz/SEEKBACKEND/internal/auth/repositories"
	authservices "github.com/samuel-lynz/SEEKBACKEND/internal/auth/services"
	cataloghandlers "github.com/samuel-lynz/SEEKBACKEND/internal/catalog/handlers"
	catalogrepos "github.com/samuel-lynz/SEEKBACKEND/internal/catalog/repositories"
	catalogsvcs "github.com/samuel-lynz/SEEKBACKEND/internal/catalog/services"
	checkouthandlers "github.com/samuel-lynz/SEEKBACKEND/internal/checkout/handlers"
	checkoutrepos "github.com/samuel-lynz/SEEKBACKEND/internal/checkout/repositories"
	checkoutsvcs "github.com/samuel-lynz/SEEKBACKEND/internal/checkout/services"
	mediahandlers "github.com/samuel-lynz/SEEKBACKEND/internal/media/handlers"
	mediarepos "github.com/samuel-lynz/SEEKBACKEND/internal/media/repositories"
	mediasvcs "github.com/samuel-lynz/SEEKBACKEND/internal/media/services"
	"github.com/samuel-lynz/SEEKBACKEND/internal/notifications"
	notificationhandlers "github.com/samuel-lynz/SEEKBACKEND/internal/notifications/handlers"
	notificationservices "github.com/samuel-lynz/SEEKBACKEND/internal/notifications/services"
	"github.com/samuel-lynz/SEEKBACKEND/internal/payments/providers"

	// Domain handlers
	orderhandlers "github.com/samuel-lynz/SEEKBACKEND/internal/orders/handlers"
	orderrepos "github.com/samuel-lynz/SEEKBACKEND/internal/orders/repositories"
	ordersvcs "github.com/samuel-lynz/SEEKBACKEND/internal/orders/services"

	paymenthandlers "github.com/samuel-lynz/SEEKBACKEND/internal/payments/handlers"
	paymentrepos "github.com/samuel-lynz/SEEKBACKEND/internal/payments/repositories"
	paymentsvcs "github.com/samuel-lynz/SEEKBACKEND/internal/payments/services"

	payouthandlers "github.com/samuel-lynz/SEEKBACKEND/internal/payouts/handlers"
	payoutrepos "github.com/samuel-lynz/SEEKBACKEND/internal/payouts/repositories"
	payoutsvcs "github.com/samuel-lynz/SEEKBACKEND/internal/payouts/services"

	producthandlers "github.com/samuel-lynz/SEEKBACKEND/internal/products/handlers"
	productrepos "github.com/samuel-lynz/SEEKBACKEND/internal/products/repositories"
	productsvcs "github.com/samuel-lynz/SEEKBACKEND/internal/products/services"

	refundhandlers "github.com/samuel-lynz/SEEKBACKEND/internal/refunds/handlers"
	refundrepos "github.com/samuel-lynz/SEEKBACKEND/internal/refunds/repositories"
	refundsvcs "github.com/samuel-lynz/SEEKBACKEND/internal/refunds/services"

	settlementhandlers "github.com/samuel-lynz/SEEKBACKEND/internal/settlements/models/handlers"
	settlementrepos "github.com/samuel-lynz/SEEKBACKEND/internal/settlements/repositories"
	settlementsvcs "github.com/samuel-lynz/SEEKBACKEND/internal/settlements/services"

	shippinghandlers "github.com/samuel-lynz/SEEKBACKEND/internal/shipping/handlers"
	shippingrepos "github.com/samuel-lynz/SEEKBACKEND/internal/shipping/repositories"
	shippingsvcs "github.com/samuel-lynz/SEEKBACKEND/internal/shipping/services"

	vendorhandlers "github.com/samuel-lynz/SEEKBACKEND/internal/vendors/handlers"
	vendorrepos "github.com/samuel-lynz/SEEKBACKEND/internal/vendors/repositories"
	vendorsvcs "github.com/samuel-lynz/SEEKBACKEND/internal/vendors/services"

	"go.mongodb.org/mongo-driver/mongo"
)

type RouterConfig struct {
	DB                  *mongo.Database
	TokenService        *authservices.TokenService
	PaystackProvider    *providers.PaystackProvider
	NotificationService *notifications.NotificationService
	NotificationBroker  *notificationservices.ClientBroker
	AttributionSecret   string
	PaystackSecretKey   string
	PaymentCallbackURL  string
	CloudflareAccountID string
	R2AccessKeyID       string
	R2SecretAccessKey   string
	R2BucketName        string
	R2PublicBaseURL     string
}

func NewRouter(cfg RouterConfig) http.Handler {
	mux := http.NewServeMux()

	if cfg.DB != nil {
		authRepo := authrepos.NewAuthRepository(cfg.DB)
		authHandler := authhandlers.NewAuthHandler(authservices.NewAuthService(authRepo, cfg.TokenService))

		mux.HandleFunc("POST /auth/register", authHandler.HandleRegister())
		mux.HandleFunc("POST /auth/login", authHandler.HandleLogin())
		mux.HandleFunc("POST /auth/refresh", authHandler.HandleRefresh())
	}

	// 1. Orders Module
	orderRepo := orderrepos.NewOrderRepository(cfg.DB)
	orderSvc := ordersvcs.NewOrderService(orderRepo, cfg.DB)
	orderH := orderhandlers.NewOrderHandler(orderSvc)

	// 2. Payments Module
	paymentRepo := paymentrepos.NewPaymentRepository(cfg.DB)
	paymentSvc := paymentsvcs.NewPaymentService(paymentRepo, cfg.DB)
	paymentH := paymenthandlers.NewPaymentHandler(paymentSvc)

	// 3. Products & Search Module
	productRepo := productrepos.NewProductRepository(cfg.DB)
	productSvc := productsvcs.NewProductService(productRepo)
	productH := producthandlers.NewProductHandler(productSvc)
	catalogRepo := catalogrepos.NewCatalogRepository(cfg.DB)
	catalogH := cataloghandlers.NewCatalogHandler(catalogsvcs.NewCatalogService(catalogRepo))
	checkoutRepo := checkoutrepos.NewCheckoutRepository(cfg.DB)
	checkoutH := checkouthandlers.NewCheckoutHandler(checkoutsvcs.NewCheckoutService(checkoutRepo))

	// 4. Payouts Module
	payoutRepo := payoutrepos.NewPayoutRepository(cfg.DB)
	payoutSvc := payoutsvcs.NewPayoutService(payoutRepo)
	payoutH := payouthandlers.NewPayoutHandler(payoutSvc)

	// 5. Refunds Module
	refundRepo := refundrepos.NewRefundRepository(cfg.DB)
	refundSvc := refundsvcs.NewRefundService(refundRepo)
	refundH := refundhandlers.NewRefundHandler(refundSvc)

	// 6. Settlements Module
	settlementRepo := settlementrepos.NewSettlementRepository(cfg.DB)
	settlementSvc := settlementsvcs.NewSettlementService(settlementRepo)
	settlementH := settlementhandlers.NewSettlementHandler(settlementSvc)

	// 7. Shipping Module
	shippingRepo := shippingrepos.NewShippingRepository(cfg.DB)
	shippingSvc := shippingsvcs.NewShippingService(shippingRepo)
	shippingH := shippinghandlers.NewShippingHandler(shippingSvc)

	// 8. Vendors & Storefront Module
	vendorRepo := vendorrepos.NewVendorRepository(cfg.DB)
	vendorSvc := vendorsvcs.NewVendorService(vendorRepo)
	vendorH := vendorhandlers.NewVendorHandler(vendorSvc)
	adminH := adminhandlers.NewAdminHandler(adminsvcs.NewAdminService(adminrepos.NewAdminRepository(cfg.DB)))
	affiliateSvc := affiliatesvcs.NewAffiliateService(affiliaterepos.NewAffiliateRepository(cfg.DB), cfg.DB)
	analyticsH := analyticshandlers.NewAnalyticsHandler(analyticssvcs.NewAnalyticsService(analyticsrepos.NewAnalyticsRepository(cfg.DB)))
	var presigner *mediasvcs.R2Presigner
	if cfg.CloudflareAccountID != "" && cfg.R2AccessKeyID != "" && cfg.R2SecretAccessKey != "" {
		presigner, _ = mediasvcs.NewR2Presigner(cfg.CloudflareAccountID, cfg.R2AccessKeyID, cfg.R2SecretAccessKey)
	}
	mediaH := mediahandlers.NewMediaHandler(mediasvcs.NewMediaService(
		mediarepos.NewMediaRepository(cfg.DB), presigner, cfg.R2BucketName, cfg.R2PublicBaseURL,
	))
	broker := cfg.NotificationBroker
	if broker == nil {
		broker = notificationservices.NewClientBroker()
	}
	notificationH := notificationhandlers.NewNotificationHandler(broker)

	protectedMux := http.NewServeMux()
	protectedMux.HandleFunc("POST /orders", orderH.HandleCreateOrder(cfg.AttributionSecret))
	protectedMux.HandleFunc("GET /orders/{id}", orderH.HandleGetOrder())
	protectedMux.HandleFunc("POST /orders/{id}/cancel", orderH.HandleCancelOrder())
	protectedMux.HandleFunc("POST /payments/initialize", paymentH.HandleInitializePayment(cfg.PaystackProvider, cfg.NotificationService, cfg.PaymentCallbackURL))
	mux.HandleFunc("POST /payments/webhooks/{provider}", paymentH.HandleProviderWebhook(cfg.PaystackSecretKey))
	protectedMux.HandleFunc("GET /affiliate/payouts", payoutH.HandleGetPayouts())
	protectedMux.HandleFunc("POST /affiliate/payouts", payoutH.HandleRequestPayout())
	protectedMux.HandleFunc("POST /affiliate/products/{id}/promote", affiliatehandlers.HandleActivatePromotion())
	protectedMux.HandleFunc("GET /affiliate/links", affiliatehandlers.HandleGetAffiliateLinks(affiliateSvc))
	protectedMux.HandleFunc("GET /affiliate/commissions", affiliatehandlers.HandleGetAffiliateCommissions(affiliateSvc))
	protectedMux.HandleFunc("GET /affiliate/balance", affiliatehandlers.HandleGetAffiliateBalance(affiliateSvc))
	protectedMux.HandleFunc("POST /affiliate/products/{id}/apply", affiliatehandlers.HandleApplyProductPromotion(affiliateSvc))
	protectedMux.HandleFunc("POST /orders/{id}/refund-requests", refundH.HandleRequestRefund())
	protectedMux.Handle("GET /vendor/settlements", http.HandlerFunc(auth.RequireCapability("vendor:manage", settlementH.HandleGetVendorSettlements())))
	protectedMux.HandleFunc("POST /vendors", vendorH.HandleCreateVendor())
	protectedMux.HandleFunc("GET /vendors/me", vendorH.HandleGetMyVendor())
	protectedMux.Handle("GET /vendor/orders", http.HandlerFunc(auth.RequireCapability("vendor:manage", vendorH.HandleGetVendorOrders())))
	protectedMux.Handle("POST /vendor/orders/{id}/fulfilment", http.HandlerFunc(auth.RequireCapability("vendor:manage", vendorH.HandleVendorFulfilment())))
	protectedMux.Handle("POST /vendor/products", http.HandlerFunc(auth.RequireCapability("vendor:manage", catalogH.HandleCreateProduct())))
	protectedMux.Handle("PATCH /vendor/products/{id}", http.HandlerFunc(auth.RequireCapability("vendor:manage", vendorH.HandleUpdateVendorProduct())))
	protectedMux.Handle("POST /vendor/products/{id}/publish", http.HandlerFunc(auth.RequireCapability("vendor:manage", vendorH.HandlePublishProduct())))
	protectedMux.Handle("GET /vendor/analytics/summary", http.HandlerFunc(auth.RequireCapability("vendor:read", analyticsH.HandleVendorAnalyticsSummary())))
	protectedMux.Handle("POST /admin/vendors/{id}/verify", http.HandlerFunc(auth.RequireCapability("vendor:verify", adminH.HandleVerifyVendor())))
	protectedMux.Handle("POST /admin/products/{id}/moderate", http.HandlerFunc(auth.RequireCapability("product:moderate", adminH.HandleModerateProduct())))
	protectedMux.Handle("GET /admin/reconciliation/exceptions", http.HandlerFunc(auth.RequireCapability("reconciliation:resolve", adminH.HandleGetReconciliationExceptions())))
	protectedMux.Handle("POST /admin/reconciliation/{id}/resolve", http.HandlerFunc(auth.RequireCapability("reconciliation:resolve", adminH.HandleResolveReconciliationException())))
	protectedMux.Handle("GET /admin/analytics/overview", http.HandlerFunc(auth.RequireCapability("admin:super", analyticsH.HandleAdminOverviewAnalytics())))
	protectedMux.Handle("POST /admin/affiliate-products/{id}/approve", http.HandlerFunc(auth.RequireCapability("admin:super", affiliatehandlers.HandleApprovePromotion(affiliateSvc))))
	protectedMux.HandleFunc("POST /assets/presign", mediaH.HandleGeneratePresignURL())
	protectedMux.HandleFunc("GET /events/stream", notificationH.HandleSSEStream())
	mux.HandleFunc("GET /products", vendorH.HandleBrowseProducts())
	mux.HandleFunc("GET /products/search", productH.HandleSearchProducts())
	mux.HandleFunc("GET /affiliate/products", affiliatehandlers.HandleGetAffiliateProducts(affiliateSvc))
	mux.HandleFunc("GET /r/{referral_code}", affiliateapi.HandleReferralRedirect(cfg.DB, cfg.AttributionSecret))
	mux.HandleFunc("POST /checkout/quote", checkoutH.HandleCheckoutQuote())
	mux.HandleFunc("POST /shipping/calculate", shippingH.HandleCalculateShipping())
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok","service":"SEEK Backend"}`))
	})
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	if cfg.DB != nil && cfg.TokenService != nil {
		cfg.TokenService.SetSessionCollection(cfg.DB.Collection("auth_sessions"))
		protectedMux.HandleFunc("POST /auth/logout", authhandlers.NewAuthHandler(authservices.NewAuthService(authrepos.NewAuthRepository(cfg.DB), cfg.TokenService)).HandleLogout())
		protectedMux.HandleFunc("GET /me", authhandlers.NewAuthHandler(authservices.NewAuthService(authrepos.NewAuthRepository(cfg.DB), cfg.TokenService)).HandleGetMe())
		mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			handler, pattern := protectedMux.Handler(r)
			if pattern == "" {
				writeNotFound(w)
				return
			}
			cfg.TokenService.Middleware(handler).ServeHTTP(w, r)
		}))
		return mux
	}

	mux.Handle("POST /auth/logout", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeNotImplemented(w, "logout is unavailable because authentication is not configured")
	}))
	mux.Handle("GET /me", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeNotImplemented(w, "current-user endpoint is unavailable because authentication is not configured")
	}))
	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeNotFound(w)
	}))
	return mux
}

func writeNotFound(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": "route not found"})
}

func writeNotImplemented(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotImplemented)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}
