package router

import (
	"net/http"

	authhandlers "github.com/samuel-lynz/SEEKBACKEND/internal/auth/handlers"
	authrepos "github.com/samuel-lynz/SEEKBACKEND/internal/auth/repositories"
	authservices "github.com/samuel-lynz/SEEKBACKEND/internal/auth/services"
	"github.com/samuel-lynz/SEEKBACKEND/internal/notifications"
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
	AttributionSecret   string
	PaystackSecretKey   string
	PaymentCallbackURL  string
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

	protectedMux := http.NewServeMux()
	protectedMux.HandleFunc("POST /orders", orderH.HandleCreateOrder(cfg.AttributionSecret))
	protectedMux.HandleFunc("GET /orders/{id}", orderH.HandleGetOrder())
	protectedMux.HandleFunc("POST /orders/{id}/cancel", orderH.HandleCancelOrder())
	protectedMux.HandleFunc("POST /payments/initialize", paymentH.HandleInitializePayment(cfg.PaystackProvider, cfg.NotificationService, cfg.PaymentCallbackURL))
	protectedMux.HandleFunc("POST /payments/webhooks/{provider}", paymentH.HandleProviderWebhook(cfg.PaystackSecretKey))
	protectedMux.HandleFunc("GET /products/search", productH.HandleSearchProducts())
	protectedMux.HandleFunc("GET /affiliate/payouts", payoutH.HandleGetPayouts())
	protectedMux.HandleFunc("POST /affiliate/payouts", payoutH.HandleRequestPayout())
	protectedMux.HandleFunc("POST /orders/{id}/refund-requests", refundH.HandleRequestRefund())
	protectedMux.HandleFunc("GET /vendor/settlements", settlementH.HandleGetVendorSettlements())
	protectedMux.HandleFunc("POST /shipping/calculate", shippingH.HandleCalculateShipping())
	protectedMux.HandleFunc("POST /vendors", vendorH.HandleCreateVendor())
	protectedMux.HandleFunc("GET /vendors/me", vendorH.HandleGetMyVendor())
	protectedMux.HandleFunc("GET /vendor/orders", vendorH.HandleGetVendorOrders())
	protectedMux.HandleFunc("POST /vendor/orders/{id}/fulfilment", vendorH.HandleVendorFulfilment())
	protectedMux.HandleFunc("PATCH /vendor/products/{id}", vendorH.HandleUpdateVendorProduct())
	protectedMux.HandleFunc("POST /vendor/products/{id}/publish", vendorH.HandlePublishProduct())
	protectedMux.HandleFunc("GET /products", vendorH.HandleBrowseProducts())

	if cfg.DB != nil && cfg.TokenService != nil {
		cfg.TokenService.SetSessionCollection(cfg.DB.Collection("auth_sessions"))
		protectedMux.Handle("POST /auth/logout", cfg.TokenService.Middleware(authhandlers.NewAuthHandler(authservices.NewAuthService(authrepos.NewAuthRepository(cfg.DB), cfg.TokenService)).HandleLogout()))
		protectedMux.Handle("GET /me", cfg.TokenService.Middleware(authhandlers.NewAuthHandler(authservices.NewAuthService(authrepos.NewAuthRepository(cfg.DB), cfg.TokenService)).HandleGetMe()))
		mux.Handle("/", cfg.TokenService.Middleware(protectedMux))
		return mux
	}

	if cfg.DB != nil {
		mux.Handle("POST /auth/logout", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, `{"error":"authentication is not configured"}`, http.StatusServiceUnavailable)
		}))
		mux.Handle("GET /me", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, `{"error":"authentication is not configured"}`, http.StatusServiceUnavailable)
		}))
	}
	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"error":"authentication is not configured"}`, http.StatusServiceUnavailable)
	}))
	return mux
}
