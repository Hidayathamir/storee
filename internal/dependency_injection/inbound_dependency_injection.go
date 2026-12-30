package dependency_injection

import (
	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/inbound/http"
	"github.com/Hidayathamir/storee/internal/inbound/http/middleware"
	"github.com/Hidayathamir/storee/internal/inbound/messaging"
	"github.com/Hidayathamir/storee/internal/inbound/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

type Controllers struct {
	UserController           *http.UserController
	AddressController        *http.AddressController
	PayoutController         *http.PayoutController
	CategoryController       *http.CategoryController
	ProductController        *http.ProductController
	ProductVariantController *http.ProductVariantController
	CartController           *http.CartController
	OrderController          *http.OrderController
	PaymentController        *http.PaymentController
	ShipmentController       *http.ShipmentController
	ReturnPhotoController    *http.ReturnPhotoController
	ProductReviewController  *http.ProductReviewController
	ProductSearchController  *http.ProductSearchController
	VoucherController        *http.VoucherController
	FlashSaleController      *http.FlashSaleController
	WishlistController       *http.WishlistController
	BundleDealController     *http.BundleDealController
	ProductReportController  *http.ProductReportController
	SellerFollowController   *http.SellerFollowController
	NotificationController   *http.NotificationController
	ChatController           *http.ChatController
	ChatSocket               *websocket.ChatSocket
	ChatReportController     *http.ChatReportController
}

func SetupControllers(cfg *config.Config, redisClient *redis.Client, usecases *Usecases) *Controllers {
	userController := http.NewUserController(cfg, usecases.UserUsecase)
	addressController := http.NewAddressController(cfg, usecases.AddressUsecase)
	payoutController := http.NewPayoutController(cfg, usecases.PayoutUsecase)
	categoryController := http.NewCategoryController(cfg, usecases.CategoryUsecase)
	productController := http.NewProductController(cfg, usecases.ProductUsecase)
	productVariantController := http.NewProductVariantController(cfg, usecases.ProductVariantUsecase)
	cartController := http.NewCartController(cfg, usecases.CartUsecase)
	orderController := http.NewOrderController(cfg, usecases.OrderUsecase)
	paymentController := http.NewPaymentController(cfg, usecases.PaymentUsecase)
	shipmentController := http.NewShipmentController(cfg, usecases.ShipmentUsecase)
	returnPhotoController := http.NewReturnPhotoController(cfg, usecases.ReturnPhotoUsecase)
	productReviewController := http.NewProductReviewController(cfg, usecases.ProductReviewUsecase)
	productSearchController := http.NewProductSearchController(cfg, usecases.ProductSearchUsecase)
	voucherController := http.NewVoucherController(cfg, usecases.VoucherUsecase)
	flashSaleController := http.NewFlashSaleController(cfg, usecases.FlashSaleUsecase)
	productReportController := http.NewProductReportController(cfg, usecases.ProductReportUsecase)
	bundleDealController := http.NewBundleDealController(cfg, usecases.BundleDealUsecase)
	wishlistController := http.NewWishlistController(cfg, usecases.WishlistUsecase)
	sellerFollowController := http.NewSellerFollowController(cfg, usecases.SellerFollowUsecase)
	notificationController := http.NewNotificationController(cfg, usecases.NotificationUsecase)
	chatController := http.NewChatController(cfg, usecases.ChatUsecase)
	chatSocket := websocket.NewChatSocket(cfg, redisClient, usecases.UserUsecase)
	chatReportController := http.NewChatReportController(cfg, usecases.ChatReportUsecase)

	return &Controllers{
		UserController:           userController,
		AddressController:        addressController,
		PayoutController:         payoutController,
		CategoryController:       categoryController,
		ProductController:        productController,
		ProductVariantController: productVariantController,
		CartController:           cartController,
		OrderController:          orderController,
		PaymentController:        paymentController,
		ShipmentController:       shipmentController,
		ReturnPhotoController:    returnPhotoController,
		ProductReviewController:  productReviewController,
		ProductSearchController:  productSearchController,
		VoucherController:        voucherController,
		FlashSaleController:      flashSaleController,
		WishlistController:       wishlistController,
		BundleDealController:     bundleDealController,
		ProductReportController:  productReportController,
		SellerFollowController:   sellerFollowController,
		NotificationController:   notificationController,
		ChatController:           chatController,
		ChatSocket:               chatSocket,
		ChatReportController:     chatReportController,
	}
}

type Consumers struct {
	EmailConsumer          *messaging.EmailConsumer
	OrderStatusConsumer    *messaging.OrderStatusConsumer
	ProductChangedConsumer *messaging.ProductChangedConsumer
}

func SetupConsumers(usecases *Usecases) *Consumers {
	emailConsumer := messaging.NewEmailConsumer(usecases.UserUsecase)
	orderStatusConsumer := messaging.NewOrderStatusConsumer(usecases.NotificationUsecase)
	productChangedConsumer := messaging.NewProductChangedConsumer(usecases.ProductSearchUsecase)

	return &Consumers{
		EmailConsumer:          emailConsumer,
		OrderStatusConsumer:    orderStatusConsumer,
		ProductChangedConsumer: productChangedConsumer,
	}
}

type Middlewares struct {
	AuthMiddleware           fiber.Handler
	CORSMiddleware           fiber.Handler
	OptionalAuthMiddleware   fiber.Handler
	AdminMiddleware          fiber.Handler
	TraceIDMiddleware        fiber.Handler
	OtelFiberMiddleware      fiber.Handler
	RecoverMiddleware        fiber.Handler
	RateLimitGuestMiddleware fiber.Handler
	LoginRateLimitMiddleware fiber.Handler
}

func SetupMiddlewares(cfg *config.Config, redisClient *redis.Client, usecases *Usecases) *Middlewares {
	authMiddleware := middleware.NewAuth(usecases.UserUsecase)
	corsMiddleware := middleware.NewCORS(cfg)
	optionalAuthMiddleware := middleware.NewOptionalAuth(usecases.UserUsecase)
	traceIDMiddleware := middleware.NewTraceID()
	otelFiberMiddleware := middleware.NewOtelFiberMiddleware()
	recoverMiddleware := middleware.NewRecover()
	rateLimitGuestMiddleware := middleware.NewRateLimitGuest(cfg, redisClient)
	loginRateLimitMiddleware := middleware.NewRateLimitLogin(cfg, redisClient)

	return &Middlewares{
		AuthMiddleware:           authMiddleware,
		CORSMiddleware:           corsMiddleware,
		OptionalAuthMiddleware:   optionalAuthMiddleware,
		AdminMiddleware:          middleware.NewAdmin(),
		TraceIDMiddleware:        traceIDMiddleware,
		OtelFiberMiddleware:      otelFiberMiddleware,
		RecoverMiddleware:        recoverMiddleware,
		RateLimitGuestMiddleware: rateLimitGuestMiddleware,
		LoginRateLimitMiddleware: loginRateLimitMiddleware,
	}
}
