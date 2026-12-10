package route

import (
	_ "github.com/Hidayathamir/storee/api" // need import for swagger
	"github.com/Hidayathamir/storee/internal/dependency_injection"
	"github.com/gofiber/contrib/websocket"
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
	setupWebsocketRoute(api, controllers)

	authenticated := api.Group("", middlewares.AuthMiddleware)
	setupAuthRoute(authenticated, controllers)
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

// setupWebsocketRoute authenticates via the token query parameter, so it is not
// behind AuthMiddleware (browsers cannot set headers on a WebSocket handshake).
func setupWebsocketRoute(router fiber.Router, controllers *dependency_injection.Controllers) {
	router.Use("/ws/notifications", func(ctx *fiber.Ctx) error {
		if websocket.IsWebSocketUpgrade(ctx) {
			return ctx.Next()
		}
		return fiber.ErrUpgradeRequired
	})
	router.Get("/ws/notifications", controllers.NotificationHandler.Handle)
}

func setupAuthRoute(router fiber.Router, controllers *dependency_injection.Controllers) {
	users := router.Group("/users")
	{
		users.Patch("/_current", controllers.UserController.Update)
		users.Get("/_current", controllers.UserController.Current)
		users.Post("/_follow", controllers.UserController.Follow)
		users.Delete("/:id/follow", controllers.UserController.Unfollow)
		users.Get("/:id/images", controllers.ImageController.GetUserImages)
		users.Get("/:id/tagged", controllers.ImageController.GetTaggedImages)
		users.Get("/:id/reposts", controllers.RepostController.List)
		users.Get("/:id/followers", controllers.UserController.GetFollowers)
		users.Get("/:id/following", controllers.UserController.GetFollowings)
		users.Get("/:id", controllers.UserController.GetProfile)
	}

	images := router.Group("/images")
	{
		images.Post("", controllers.ImageController.PresignUpload)
		images.Post("/_confirm", controllers.ImageController.ConfirmUpload)
		images.Post("/_like", controllers.ImageController.Like)
		images.Post("/_comment", controllers.ImageController.Comment)
		images.Post("/_save", controllers.SavedController.Save)
		images.Post("/:imageId/_repost", controllers.RepostController.Repost)
		images.Delete("/:imageId/_repost", controllers.RepostController.Unrepost)
		images.Get("/_search", controllers.ImageController.SearchImages)
		images.Get("/:imageId", controllers.ImageController.GetImage)
		images.Delete("/:imageId", controllers.ImageController.DeleteImage)
		images.Patch("/:imageId", controllers.ImageController.UpdateImage)
		images.Get("/:imageId/likes", controllers.ImageController.GetLike)
		images.Delete("/:imageId/like", controllers.ImageController.Unlike)
		images.Delete("/:imageId/save", controllers.SavedController.Unsave)
		images.Get("/:imageId/comments", controllers.ImageController.GetComment)
		images.Delete("/:imageId/comments/:commentId", controllers.ImageController.DeleteImageComment)
		images.Patch("/:imageId/comments/:commentId", controllers.ImageController.UpdateImageComment)
		images.Post("/:imageId/comments/:commentId/like", controllers.ImageController.LikeComment)
		images.Delete("/:imageId/comments/:commentId/like", controllers.ImageController.UnlikeComment)
	}

	router.Get("/feed", controllers.ImageController.GetFeed)
	router.Get("/explore", controllers.ImageController.Explore)
	router.Get("/saved", controllers.SavedController.List)

	notifications := router.Group("/notifications")
	{
		notifications.Get("", controllers.NotificationController.List)
		notifications.Post("/_read", controllers.NotificationController.MarkRead)
		notifications.Post("/_read_all", controllers.NotificationController.MarkAllRead)
		notifications.Get("/_unread_count", controllers.NotificationController.UnreadCount)
	}

	chats := router.Group("/chats")
	{
		chats.Post("", controllers.ChatController.Send)
		chats.Get("/conversations", controllers.ChatController.ListConversations)
		chats.Post("/_read", controllers.ChatController.MarkRead)
		chats.Get("/_unread_count", controllers.ChatController.UnreadCount)
		chats.Get("/:userId", controllers.ChatController.GetThread)
	}

	stories := router.Group("/stories")
	{
		stories.Post("", controllers.StoryController.Create)
		stories.Get("", controllers.StoryController.List)
		stories.Post("/:id/_seen", controllers.StoryController.MarkSeen)
		stories.Get("/:id/viewers", controllers.StoryController.GetViewers)
		stories.Get("/:userId", controllers.StoryController.GetByUserID)
		stories.Delete("/:id", controllers.StoryController.Delete)
	}

	hashtags := router.Group("/hashtags")
	{
		hashtags.Get("/:tag/images", controllers.HashtagController.GetImages)
	}
}
