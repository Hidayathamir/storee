package route

import (
	_ "github.com/Hidayathamir/storee/api"
	"github.com/Hidayathamir/storee/internal/dependency_injection"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"
)

func Setup(app *fiber.App, controllers *dependency_injection.Controllers, middlewares *dependency_injection.Middlewares, imageProxyEndpoint string, imageProxyMaxBytes int64) {
	root := app.Group("")

	root.Use(middlewares.RecoverMiddleware)

	setupHomeRoute(root)
	setupSwaggerRoute(root)

	// The reason CORS runs first on the API group is because preflight carries no Authorization header and must not hit auth.
	api := root.Group("/api", middlewares.CORSMiddleware, middlewares.OtelFiberMiddleware, middlewares.TraceIDMiddleware)

	// The reason the proxy registers only when an internal endpoint is given is because host dev reaches MinIO directly and needs no proxy.
	if imageProxyEndpoint != "" {
		// The reason the proxy group is scoped to /image is because a root group registers its middleware for every path and would double-count /api spans.
		// The reason CORS also guards the proxy is because a presigned PUT is non-simple, so the browser preflights it before any bytes move.
		proxy := root.Group("/image", middlewares.CORSMiddleware, middlewares.OtelFiberMiddleware, middlewares.TraceIDMiddleware)
		setupImageProxyRoute(proxy, imageProxyEndpoint, imageProxyMaxBytes)
	}

	setupGuestRoute(api, controllers, middlewares)
	setupPaymentCallbackRoute(api, controllers, middlewares)
	setupProductPublicRoute(api, controllers, middlewares)

	// The reason setupAuthRoute takes the plain api group is because an empty-prefix AuthMiddleware group also guards routes registered later on the parent.
	setupAuthRoute(api, controllers, middlewares)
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
		users.Post("/_resend_verification", middlewares.RateLimitGuestMiddleware, controllers.UserController.ResendVerification)
		users.Post("/_forgot_password", middlewares.RateLimitGuestMiddleware, controllers.UserController.ForgotPassword)
		users.Post("/_reset_password", middlewares.RateLimitGuestMiddleware, controllers.UserController.ResetPassword)
	}
}

func setupPaymentCallbackRoute(router fiber.Router, controllers *dependency_injection.Controllers, middlewares *dependency_injection.Middlewares) {
	payments := router.Group("/payments")
	{
		payments.Post("/:id/confirm", middlewares.RateLimitGuestMiddleware, controllers.PaymentController.Confirm)
	}
}

func setupProductPublicRoute(router fiber.Router, controllers *dependency_injection.Controllers, middlewares *dependency_injection.Middlewares) {
	products := router.Group("/products")
	{
		products.Get("", middlewares.OptionalAuthMiddleware, controllers.ProductController.List)
		products.Get("/_search", middlewares.OptionalAuthMiddleware, controllers.ProductSearchController.Search)
		products.Get("/_reviews", middlewares.AuthMiddleware, controllers.ProductReviewController.ListBySeller)
		products.Get("/_reports", middlewares.AuthMiddleware, middlewares.AdminMiddleware, controllers.ProductReportController.List)
		products.Get("/_viewed", middlewares.AuthMiddleware, controllers.ProductSearchController.ListViewed)
		products.Get("/_recommended", middlewares.OptionalAuthMiddleware, controllers.ProductSearchController.Recommend)
		products.Get("/:id", middlewares.OptionalAuthMiddleware, controllers.ProductController.GetByID)
		products.Get("/:id/reviews", middlewares.OptionalAuthMiddleware, controllers.ProductReviewController.ListByProduct)
		products.Get("/:id/reviews/_mine", middlewares.AuthMiddleware, controllers.ProductReviewController.GetMine)
		products.Get("/:id/reviews/summary", middlewares.OptionalAuthMiddleware, controllers.ProductReviewController.GetSummary)
	}
	users := router.Group("/users")
	{
		users.Get("/:id/followers", middlewares.OptionalAuthMiddleware, controllers.SellerFollowController.ListFollowers)
		users.Get("/:id/following", middlewares.OptionalAuthMiddleware, controllers.SellerFollowController.ListFollowing)
		users.Get("/:id/vouchers", middlewares.OptionalAuthMiddleware, controllers.VoucherController.ListOfShop)
	}
	// The reason the category tree is public but writes stay authenticated is because guests must browse the filter while mutations still need a session.
	categories := router.Group("/categories")
	{
		categories.Get("", middlewares.OptionalAuthMiddleware, controllers.CategoryController.Tree)
	}
}

func setupAuthRoute(router fiber.Router, controllers *dependency_injection.Controllers, middlewares *dependency_injection.Middlewares) {
	users := router.Group("/users")
	{
		users.Patch("/_current", middlewares.AuthMiddleware, controllers.UserController.Update)
		users.Post("/_current/avatar", middlewares.AuthMiddleware, controllers.UserController.UploadAvatar)
		users.Get("/_current", middlewares.AuthMiddleware, controllers.UserController.Current)
		users.Post("/_logout", middlewares.AuthMiddleware, controllers.UserController.Logout)
		users.Get("/_banned", middlewares.AuthMiddleware, middlewares.AdminMiddleware, controllers.UserController.ListBanned)
		users.Put("/:id/ban", middlewares.AuthMiddleware, middlewares.AdminMiddleware, controllers.UserController.Ban)
		users.Delete("/:id/ban", middlewares.AuthMiddleware, middlewares.AdminMiddleware, controllers.UserController.Unban)
		users.Post("/:id/follow", middlewares.AuthMiddleware, controllers.SellerFollowController.Follow)
		users.Delete("/:id/follow", middlewares.AuthMiddleware, controllers.SellerFollowController.Unfollow)
		users.Get("/:id/follow/status", middlewares.AuthMiddleware, controllers.SellerFollowController.GetStatus)
		// The reason public /:id registers after the literal _current routes is because Fiber matches in registration order and runs group middleware for later routes on the same mount.
		users.Get("/:id/shop", middlewares.OptionalAuthMiddleware, controllers.UserController.GetShop)
		users.Get("/:id", middlewares.OptionalAuthMiddleware, controllers.UserController.GetPublic)
	}

	wishlist := router.Group("/wishlist")
	{
		wishlist.Get("", middlewares.AuthMiddleware, controllers.WishlistController.List)
	}

	notifications := router.Group("/notifications")
	{
		notifications.Get("/unread-count", middlewares.AuthMiddleware, controllers.NotificationController.UnreadCount)
		notifications.Put("/read-all", middlewares.AuthMiddleware, controllers.NotificationController.MarkAllRead)
		notifications.Get("", middlewares.AuthMiddleware, controllers.NotificationController.List)
		notifications.Put("/:id/read", middlewares.AuthMiddleware, controllers.NotificationController.MarkRead)
	}

	chats := router.Group("/chats")
	{
		chats.Get("/_ws", middlewares.AuthMiddleware, controllers.ChatSocket.Handle)
		chats.Get("/unread-count", middlewares.AuthMiddleware, controllers.ChatController.UnreadCount)
		chats.Get("", middlewares.AuthMiddleware, controllers.ChatController.ListConversations)
		chats.Post("", middlewares.AuthMiddleware, controllers.ChatController.Send)
		chats.Get("/_reports", middlewares.AuthMiddleware, middlewares.AdminMiddleware, controllers.ChatReportController.List)
		chats.Get("/_reports/:id", middlewares.AuthMiddleware, middlewares.AdminMiddleware, controllers.ChatReportController.Get)
		chats.Get("/_reports/:id/photos/:chatId", middlewares.AuthMiddleware, middlewares.AdminMiddleware, controllers.ChatReportController.GetPhoto)
		chats.Put("/_reports/:id/resolve", middlewares.AuthMiddleware, middlewares.AdminMiddleware, controllers.ChatReportController.Resolve)
		chats.Post("/:userId/reports", middlewares.AuthMiddleware, controllers.ChatReportController.Create)
		chats.Put("/:userId/block", middlewares.AuthMiddleware, controllers.ChatController.Block)
		chats.Delete("/:userId/block", middlewares.AuthMiddleware, controllers.ChatController.Unblock)
		chats.Get("/photos/:id", middlewares.AuthMiddleware, controllers.ChatController.GetPhoto)
		chats.Post("/:userId/photos", middlewares.AuthMiddleware, controllers.ChatController.SendPhoto)
		chats.Get("/:userId", middlewares.AuthMiddleware, controllers.ChatController.GetThread)
		chats.Put("/:userId/read", middlewares.AuthMiddleware, controllers.ChatController.MarkRead)
	}

	payouts := router.Group("/payouts")
	{
		payouts.Post("", middlewares.AuthMiddleware, controllers.PayoutController.Create)
		payouts.Get("", middlewares.AuthMiddleware, controllers.PayoutController.List)
	}

	addresses := router.Group("/addresses")
	{
		addresses.Post("", middlewares.AuthMiddleware, controllers.AddressController.Create)
		addresses.Get("", middlewares.AuthMiddleware, controllers.AddressController.List)
		addresses.Put("/:id", middlewares.AuthMiddleware, controllers.AddressController.Update)
		addresses.Delete("/:id", middlewares.AuthMiddleware, controllers.AddressController.Delete)
		addresses.Put("/:id/default", middlewares.AuthMiddleware, controllers.AddressController.SetDefault)
	}

	categories := router.Group("/categories")
	{
		categories.Post("", middlewares.AuthMiddleware, middlewares.AdminMiddleware, controllers.CategoryController.Create)
		categories.Put("/:id", middlewares.AuthMiddleware, middlewares.AdminMiddleware, controllers.CategoryController.Update)
		categories.Delete("/:id", middlewares.AuthMiddleware, middlewares.AdminMiddleware, controllers.CategoryController.Delete)
	}

	products := router.Group("/products")
	{
		products.Post("", middlewares.AuthMiddleware, controllers.ProductController.Create)
		products.Put("/:id", middlewares.AuthMiddleware, controllers.ProductController.Update)
		products.Delete("/:id", middlewares.AuthMiddleware, controllers.ProductController.Delete)
		products.Post("/:id/images", middlewares.AuthMiddleware, controllers.ProductController.UploadImage)
		products.Delete("/:id/images", middlewares.AuthMiddleware, controllers.ProductController.DeleteImage)
		products.Post("/:id/reviews", middlewares.AuthMiddleware, controllers.ProductReviewController.Create)
		products.Post("/:id/reports", middlewares.AuthMiddleware, controllers.ProductReportController.Create)
		products.Put("/_reports/:id/resolve", middlewares.AuthMiddleware, middlewares.AdminMiddleware, controllers.ProductReportController.Resolve)
		products.Put("/:id/removal", middlewares.AuthMiddleware, middlewares.AdminMiddleware, controllers.ProductReportController.RemoveProduct)
		products.Delete("/:id/removal", middlewares.AuthMiddleware, middlewares.AdminMiddleware, controllers.ProductReportController.RestoreProduct)
		products.Get("/:id/bundle-deals", controllers.BundleDealController.ListOfProduct)
		products.Post("/:id/views", middlewares.AuthMiddleware, controllers.ProductSearchController.RecordView)
		products.Post("/:id/wishlist", middlewares.AuthMiddleware, controllers.WishlistController.Add)
		products.Delete("/:id/wishlist", middlewares.AuthMiddleware, controllers.WishlistController.Remove)
		products.Get("/:id/wishlist/status", middlewares.AuthMiddleware, controllers.WishlistController.GetStatus)
		products.Post("/_reindex", middlewares.AuthMiddleware, middlewares.AdminMiddleware, controllers.ProductSearchController.Reindex)
		products.Put("/:id/reviews/:review_id", middlewares.AuthMiddleware, controllers.ProductReviewController.Update)
		products.Delete("/:id/reviews/:review_id", middlewares.AuthMiddleware, controllers.ProductReviewController.Delete)
		products.Post("/:id/reviews/:review_id/photos", middlewares.AuthMiddleware, controllers.ProductReviewController.AddPhoto)
		products.Delete("/:id/reviews/:review_id/photos/:photo_id", middlewares.AuthMiddleware, controllers.ProductReviewController.DeletePhoto)
		products.Put("/:id/reviews/:review_id/reply", middlewares.AuthMiddleware, controllers.ProductReviewController.Reply)
		products.Post("/:id/variants", middlewares.AuthMiddleware, controllers.ProductVariantController.Create)
		products.Get("/:id/variants", middlewares.AuthMiddleware, controllers.ProductVariantController.List)
	}
	variants := router.Group("/variants")
	{
		variants.Put("/:id", middlewares.AuthMiddleware, controllers.ProductVariantController.Update)
		variants.Delete("/:id", middlewares.AuthMiddleware, controllers.ProductVariantController.Delete)
	}

	cart := router.Group("/cart")
	{
		cart.Post("/items", middlewares.AuthMiddleware, controllers.CartController.Add)
		cart.Get("", middlewares.AuthMiddleware, controllers.CartController.Get)
		cart.Get("/vouchers", middlewares.AuthMiddleware, controllers.CartController.ListVouchers)
		cart.Post("/preview", middlewares.AuthMiddleware, controllers.CartController.Preview)
		cart.Put("/items/:id", middlewares.AuthMiddleware, controllers.CartController.Update)
		cart.Delete("/items/:id", middlewares.AuthMiddleware, controllers.CartController.Delete)
	}

	vouchers := router.Group("/vouchers")
	{
		vouchers.Post("", middlewares.AuthMiddleware, controllers.VoucherController.Create)
		vouchers.Get("", middlewares.AuthMiddleware, controllers.VoucherController.List)
		vouchers.Get("/:id", middlewares.AuthMiddleware, controllers.VoucherController.GetByID)
		vouchers.Put("/:id", middlewares.AuthMiddleware, controllers.VoucherController.Update)
		vouchers.Delete("/:id", middlewares.AuthMiddleware, controllers.VoucherController.Delete)
	}

	bundleDeals := router.Group("/bundle-deals")
	{
		bundleDeals.Post("", middlewares.AuthMiddleware, controllers.BundleDealController.Create)
		bundleDeals.Get("", middlewares.AuthMiddleware, controllers.BundleDealController.ListOwn)
		bundleDeals.Put("/:id", middlewares.AuthMiddleware, controllers.BundleDealController.Update)
		bundleDeals.Delete("/:id", middlewares.AuthMiddleware, controllers.BundleDealController.Delete)
	}

	flashSales := router.Group("/flash-sales")
	{
		flashSales.Post("", middlewares.AuthMiddleware, controllers.FlashSaleController.Create)
		flashSales.Get("", middlewares.AuthMiddleware, controllers.FlashSaleController.List)
		flashSales.Get("/:id", middlewares.AuthMiddleware, controllers.FlashSaleController.GetByID)
		flashSales.Put("/:id", middlewares.AuthMiddleware, controllers.FlashSaleController.Update)
		flashSales.Delete("/:id", middlewares.AuthMiddleware, controllers.FlashSaleController.Delete)
	}

	orders := router.Group("/orders")
	{
		orders.Post("", middlewares.AuthMiddleware, controllers.OrderController.Create)
		orders.Get("", middlewares.AuthMiddleware, controllers.OrderController.List)
		orders.Get("/_balance", middlewares.AuthMiddleware, controllers.PayoutController.Balance)
		orders.Get("/_dashboard", middlewares.AuthMiddleware, controllers.OrderController.Dashboard)
		orders.Get("/:id", middlewares.AuthMiddleware, controllers.OrderController.GetByID)
		orders.Post("/:id/pay", middlewares.AuthMiddleware, controllers.PaymentController.Pay)
		orders.Post("/:id/cancel", middlewares.AuthMiddleware, controllers.OrderController.Cancel)
		orders.Post("/:id/shipments", middlewares.AuthMiddleware, controllers.ShipmentController.Create)
		orders.Post("/:id/complete", middlewares.AuthMiddleware, controllers.ShipmentController.Complete)
		orders.Post("/:id/return", middlewares.AuthMiddleware, controllers.ShipmentController.RequestReturn)
		orders.Post("/:id/return/photos", middlewares.AuthMiddleware, controllers.ReturnPhotoController.Add)
		orders.Get("/:id/return/photos/:photoId", middlewares.AuthMiddleware, controllers.ReturnPhotoController.Get)
		orders.Post("/:id/return/dispute", middlewares.AuthMiddleware, controllers.ShipmentController.DisputeReturn)
		orders.Post("/:id/return/approve", middlewares.AuthMiddleware, controllers.ShipmentController.ApproveReturn)
		orders.Post("/:id/return/reject", middlewares.AuthMiddleware, controllers.ShipmentController.RejectReturn)
		orders.Get("/:id/shipment", middlewares.AuthMiddleware, controllers.ShipmentController.GetByOrderID)
		orders.Get("/:id/shipments", middlewares.AuthMiddleware, controllers.ShipmentController.GetByOrderID)
	}
}
