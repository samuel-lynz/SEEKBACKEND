package router

import (
	"net/http"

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

	// 1. Orders Module
	orderRepo := orderrepos.NewOrderRepository(cfg.DB)
	orderSvc := ordersvcs.NewOrderService(orderRepo, cfg.DB)
	orderH := orderhandlers.NewOrderHandler(orderSvc)

	mux.HandleFunc("POST /orders", orderH.HandleCreateOrder(cfg.AttributionSecret))
	mux.HandleFunc("GET /orders/{id}", orderH.HandleGetOrder())
	mux.HandleFunc("POST /orders/{id}/cancel", orderH.HandleCancelOrder())

	// 2. Payments Module
	paymentRepo := paymentrepos.NewPaymentRepository(cfg.DB)
	paymentSvc := paymentsvcs.NewPaymentService(paymentRepo, cfg.DB)
	paymentH := paymenthandlers.NewPaymentHandler(paymentSvc)

	mux.HandleFunc("POST /payments/initialize", paymentH.HandleInitializePayment(cfg.PaystackProvider, cfg.NotificationService, cfg.PaymentCallbackURL))
	mux.HandleFunc("POST /payments/webhooks/{provider}", paymentH.HandleProviderWebhook(cfg.PaystackSecretKey))

	// 3. Products & Search Module
	productRepo := productrepos.NewProductRepository(cfg.DB)
	productSvc := productsvcs.NewProductService(productRepo)
	productH := producthandlers.NewProductHandler(productSvc)

	mux.HandleFunc("GET /products/search", productH.HandleSearchProducts())

	// 4. Payouts Module
	payoutRepo := payoutrepos.NewPayoutRepository(cfg.DB)
	payoutSvc := payoutsvcs.NewPayoutService(payoutRepo)
	payoutH := payouthandlers.NewPayoutHandler(payoutSvc)

	mux.HandleFunc("GET /affiliate/payouts", payoutH.HandleGetPayouts())
	mux.HandleFunc("POST /affiliate/payouts", payoutH.HandleRequestPayout())

	// 5. Refunds Module
	refundRepo := refundrepos.NewRefundRepository(cfg.DB)
	refundSvc := refundsvcs.NewRefundService(refundRepo)
	refundH := refundhandlers.NewRefundHandler(refundSvc)

	mux.HandleFunc("POST /orders/{id}/refund-requests", refundH.HandleRequestRefund())

	// 6. Settlements Module
	settlementRepo := settlementrepos.NewSettlementRepository(cfg.DB)
	settlementSvc := settlementsvcs.NewSettlementService(settlementRepo)
	settlementH := settlementhandlers.NewSettlementHandler(settlementSvc)

	mux.HandleFunc("GET /vendor/settlements", settlementH.HandleGetVendorSettlements())

	// 7. Shipping Module
	shippingRepo := shippingrepos.NewShippingRepository(cfg.DB)
	shippingSvc := shippingsvcs.NewShippingService(shippingRepo)
	shippingH := shippinghandlers.NewShippingHandler(shippingSvc)

	mux.HandleFunc("POST /shipping/calculate", shippingH.HandleCalculateShipping())

	// 8. Vendors & Storefront Module
	vendorRepo := vendorrepos.NewVendorRepository(cfg.DB)
	vendorSvc := vendorsvcs.NewVendorService(vendorRepo)
	vendorH := vendorhandlers.NewVendorHandler(vendorSvc)

	mux.HandleFunc("POST /vendors", vendorH.HandleCreateVendor())
	mux.HandleFunc("GET /vendors/me", vendorH.HandleGetMyVendor())
	mux.HandleFunc("GET /vendor/orders", vendorH.HandleGetVendorOrders())
	mux.HandleFunc("POST /vendor/orders/{id}/fulfilment", vendorH.HandleVendorFulfilment())
	mux.HandleFunc("PATCH /vendor/products/{id}", vendorH.HandleUpdateVendorProduct())
	mux.HandleFunc("POST /vendor/products/{id}/publish", vendorH.HandlePublishProduct())
	mux.HandleFunc("GET /products", vendorH.HandleBrowseProducts())

	if cfg.TokenService == nil {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, `{"error":"authentication is not configured"}`, http.StatusServiceUnavailable)
		})
	}
	cfg.TokenService.SetSessionCollection(cfg.DB.Collection("auth_sessions"))
	return cfg.TokenService.Middleware(mux)
}
