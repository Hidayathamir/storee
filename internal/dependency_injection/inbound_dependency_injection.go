package dependency_injection

import (
	"github.com/Hidayathamir/golang-clean-architecture/internal/config"
	"github.com/Hidayathamir/golang-clean-architecture/internal/inbound/http"
	"github.com/Hidayathamir/golang-clean-architecture/internal/inbound/http/middleware"
	"github.com/Hidayathamir/golang-clean-architecture/internal/inbound/messaging"
	"github.com/Hidayathamir/golang-clean-architecture/internal/inbound/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

type Controllers struct {
	UserController         *http.UserController
	ImageController        *http.ImageController
	NotificationController *http.NotificationController
	NotificationHandler    *websocket.NotificationHandler
	NotificationSubscriber *websocket.NotificationSubscriber
	ChatController         *http.ChatController
	StoryController        *http.StoryController
	SavedController        *http.SavedController
	RepostController       *http.RepostController
	HashtagController      *http.HashtagController
}

type Hubs struct {
	NotificationHub *websocket.Hub
}

func SetupHubs() *Hubs {
	return &Hubs{
		NotificationHub: websocket.NewHub(),
	}
}

func SetupControllers(cfg *config.Config, redisClient *redis.Client, hubs *Hubs, usecases *Usecases) *Controllers {
	userController := http.NewUserController(cfg, usecases.UserUsecase)
	imageController := http.NewImageController(cfg, usecases.ImageUsecase)
	notificationController := http.NewNotificationController(cfg, usecases.NotifUsecase)
	notificationHandler := websocket.NewNotificationHandler(hubs.NotificationHub, usecases.UserUsecase)
	notificationSubscriber := websocket.NewNotificationSubscriber(redisClient, hubs.NotificationHub)
	chatController := http.NewChatController(cfg, usecases.ChatUsecase)
	storyController := http.NewStoryController(cfg, usecases.StoryUsecase)
	savedController := http.NewSavedController(cfg, usecases.SavedUsecase)
	repostController := http.NewRepostController(cfg, usecases.RepostUsecase)
	hashtagController := http.NewHashtagController(cfg, usecases.HashtagUsecase)
	return &Controllers{
		UserController:         userController,
		ImageController:        imageController,
		NotificationController: notificationController,
		NotificationHandler:    notificationHandler,
		NotificationSubscriber: notificationSubscriber,
		ChatController:         chatController,
		StoryController:        storyController,
		SavedController:        savedController,
		RepostController:       repostController,
		HashtagController:      hashtagController,
	}
}

type Consumers struct {
	ImageConsumer *messaging.ImageConsumer
	NotifConsumer *messaging.NotifConsumer
	UserConsumer  *messaging.UserConsumer
	EmailConsumer *messaging.EmailConsumer
}

func SetupConsumers(cfg *config.Config, usecases *Usecases) *Consumers {
	imageConsumer := messaging.NewImageConsumer(usecases.ImageUsecase)
	notifConsumer := messaging.NewNotifConsumer(usecases.NotifUsecase)
	userConsumer := messaging.NewUserConsumer(usecases.UserUsecase)
	emailConsumer := messaging.NewEmailConsumer(usecases.UserUsecase)

	return &Consumers{
		ImageConsumer: imageConsumer,
		NotifConsumer: notifConsumer,
		UserConsumer:  userConsumer,
		EmailConsumer: emailConsumer,
	}
}

type Middlewares struct {
	AuthMiddleware           fiber.Handler
	TraceIDMiddleware        fiber.Handler
	OtelFiberMiddleware      fiber.Handler
	RecoverMiddleware        fiber.Handler
	RateLimitGuestMiddleware fiber.Handler
	LoginRateLimitMiddleware fiber.Handler
}

func SetupMiddlewares(cfg *config.Config, redisClient *redis.Client, usecases *Usecases) *Middlewares {
	authMiddleware := middleware.NewAuth(usecases.UserUsecase)
	traceIDMiddleware := middleware.NewTraceID()
	otelFiberMiddleware := middleware.NewOtelFiberMiddleware()
	recoverMiddleware := middleware.NewRecover()
	rateLimitGuestMiddleware := middleware.NewRateLimitGuest(cfg, redisClient)
	loginRateLimitMiddleware := middleware.NewRateLimitLogin(cfg, redisClient)

	return &Middlewares{
		AuthMiddleware:           authMiddleware,
		TraceIDMiddleware:        traceIDMiddleware,
		OtelFiberMiddleware:      otelFiberMiddleware,
		RecoverMiddleware:        recoverMiddleware,
		RateLimitGuestMiddleware: rateLimitGuestMiddleware,
		LoginRateLimitMiddleware: loginRateLimitMiddleware,
	}
}
