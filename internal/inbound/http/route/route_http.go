package route

import (
	_ "github.com/Hidayathamir/storee/api" // The reason need import for swagger
	"github.com/Hidayathamir/storee/internal/dependency_injection"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"
)

func Setup(app *fiber.App, controllers *dependency_injection.Controllers, middlewares *dependency_injection.Middlewares) {
	root := app.Group("")

	root.Use(middlewares.RecoverMiddleware)

	setupHomeRoute(root)
	setupSwaggerRoute(root)

	api := root.Group("/api", middlewares.OtelFiberMiddleware, middlewares.TraceIDMiddleware)

	setupGuestRoute(api, controllers, middlewares)
	setupPaymentCallbackRoute(api, controllers, middlewares)
	setupProductPublicRoute(api, controllers, middlewares)

	authenticated := api.Group("", middlewares.AuthMiddleware)
	setupAuthRoute(authenticated, controllers, middlewares)
}

func setupHomeRoute(router fiber.Router) {
	router.Get("/", func(ctx *fiber.Ctx) error {
		return ctx.SendString("hi")
	})
}

func setupSwaggerRoute(router fiber.Router) {
	router.Get("/swagger/*", swagger.HandlerDefault)
}

func setupGuestRoute(router fiber.Router, controllers *dependency_injection.Controllers, middlewares *dependency_injection.Middlewares) {
	users := router.Group("/users")
	{
		users.Post("", middlewares.RateLimitGuestMiddleware, controllers.UserController.Register)
		users.Post("/_login", middlewares.RateLimitGuestMiddleware, middlewares.LoginRateLimitMiddleware, controllers.UserController.Login)
		users.Get("/_verify_email", middlewares.RateLimitGuestMiddleware, controllers.UserController.VerifyEmail)
	}
}

// The reason the payment callback sits outside the auth group is because the gateway holds no user session, so the per-payment token is its only credential and the guest rate limit bounds guessing.
func setupPaymentCallbackRoute(router fiber.Router, controllers *dependency_injection.Controllers, middlewares *dependency_injection.Middlewares) {
	payments := router.Group("/payments")
	{
		payments.Post("/:id/confirm", middlewares.RateLimitGuestMiddleware, controllers.PaymentController.Confirm)
	}
}

func setupProductPublicRoute(router fiber.Router, controllers *dependency_injection.Controllers, middlewares *dependency_injection.Middlewares) {
	products := router.Group("/products")
	{
		// The reason public reads pass through optional auth is because guests
		// must see only active products while the signed-in seller must also
		// see drafts.
		products.Get("", middlewares.OptionalAuthMiddleware, controllers.ProductController.List)
		products.Get("/_search", middlewares.OptionalAuthMiddleware, controllers.ProductSearchController.Search)
		products.Get("/:id", middlewares.OptionalAuthMiddleware, controllers.ProductController.GetByID)
		products.Get("/:id/reviews", middlewares.OptionalAuthMiddleware, controllers.ProductReviewController.ListByProduct)
		products.Get("/:id/reviews/summary", middlewares.OptionalAuthMiddleware, controllers.ProductReviewController.GetSummary)
	}
	users := router.Group("/users")
	{
		users.Get("/:id/followers", middlewares.OptionalAuthMiddleware, controllers.SellerFollowController.ListFollowers)
		users.Get("/:id/following", middlewares.OptionalAuthMiddleware, controllers.SellerFollowController.ListFollowing)
	}
}

func setupAuthRoute(router fiber.Router, controllers *dependency_injection.Controllers, middlewares *dependency_injection.Middlewares) {
	users := router.Group("/users")
	{
		users.Patch("/_current", controllers.UserController.Update)
		users.Get("/_current", controllers.UserController.Current)
		users.Post("/:id/follow", controllers.SellerFollowController.Follow)
		users.Delete("/:id/follow", controllers.SellerFollowController.Unfollow)
		users.Get("/:id/follow/status", controllers.SellerFollowController.GetStatus)
	}

	wishlist := router.Group("/wishlist")
	{
		wishlist.Get("", controllers.WishlistController.List)
	}

	notifications := router.Group("/notifications")
	{
		notifications.Get("/unread-count", controllers.NotificationController.UnreadCount)
		notifications.Put("/read-all", controllers.NotificationController.MarkAllRead)
		notifications.Get("", controllers.NotificationController.List)
		notifications.Put("/:id/read", controllers.NotificationController.MarkRead)
	}

	addresses := router.Group("/addresses")
	{
		addresses.Post("", controllers.AddressController.Create)
		addresses.Get("", controllers.AddressController.List)
		addresses.Put("/:id", controllers.AddressController.Update)
		addresses.Delete("/:id", controllers.AddressController.Delete)
		addresses.Put("/:id/default", controllers.AddressController.SetDefault)
	}

	categories := router.Group("/categories")
	{
		categories.Post("", controllers.CategoryController.Create)
		categories.Get("", controllers.CategoryController.Tree)
		categories.Put("/:id", controllers.CategoryController.Update)
		categories.Delete("/:id", controllers.CategoryController.Delete)
	}

	products := router.Group("/products")
	{
		products.Post("", controllers.ProductController.Create)
		products.Put("/:id", controllers.ProductController.Update)
		products.Delete("/:id", controllers.ProductController.Delete)
		products.Post("/:id/images", controllers.ProductController.UploadImage)
		products.Post("/:id/reviews", controllers.ProductReviewController.Create)
		products.Post("/:id/wishlist", controllers.WishlistController.Add)
		products.Delete("/:id/wishlist", controllers.WishlistController.Remove)
		products.Get("/:id/wishlist/status", controllers.WishlistController.GetStatus)
		products.Post("/_reindex", controllers.ProductSearchController.Reindex)
		products.Put("/:id/reviews/:review_id", controllers.ProductReviewController.Update)
		products.Delete("/:id/reviews/:review_id", controllers.ProductReviewController.Delete)
		products.Post("/:id/variants", controllers.ProductVariantController.Create)
		products.Get("/:id/variants", controllers.ProductVariantController.List)
	}
	variants := router.Group("/variants")
	{
		variants.Put("/:id", controllers.ProductVariantController.Update)
		variants.Delete("/:id", controllers.ProductVariantController.Delete)
	}

	cart := router.Group("/cart")
	{
		cart.Post("/items", controllers.CartController.Add)
		cart.Get("", controllers.CartController.Get)
		cart.Post("/preview", controllers.CartController.Preview)
		cart.Put("/items/:id", controllers.CartController.Update)
		cart.Delete("/items/:id", controllers.CartController.Delete)
	}

	vouchers := router.Group("/vouchers")
	{
		vouchers.Post("", controllers.VoucherController.Create)
		vouchers.Get("", controllers.VoucherController.List)
		vouchers.Get("/:id", controllers.VoucherController.GetByID)
		vouchers.Put("/:id", controllers.VoucherController.Update)
		vouchers.Delete("/:id", controllers.VoucherController.Delete)
	}

	flashSales := router.Group("/flash-sales")
	{
		flashSales.Post("", controllers.FlashSaleController.Create)
		flashSales.Get("", controllers.FlashSaleController.List)
		flashSales.Get("/:id", controllers.FlashSaleController.GetByID)
		flashSales.Put("/:id", controllers.FlashSaleController.Update)
		flashSales.Delete("/:id", controllers.FlashSaleController.Delete)
	}

	orders := router.Group("/orders")
	{
		orders.Post("", controllers.OrderController.Create)
		orders.Get("", controllers.OrderController.List)
		orders.Get("/:id", controllers.OrderController.GetByID)
		orders.Post("/:id/pay", controllers.PaymentController.Pay)
		orders.Post("/:id/shipments", controllers.ShipmentController.Create)
		orders.Post("/:id/complete", controllers.ShipmentController.Complete)
		orders.Get("/:id/shipment", controllers.ShipmentController.GetByOrderID)
	}
}
