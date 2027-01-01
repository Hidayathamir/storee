package notificationusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/outbound/cache"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockUsecaseNotification.go -pkg=mock . NotificationUsecase

type NotificationUsecase interface {
	Record(ctx context.Context, req dto.OrderStatusEvent) error
	RecordReviewReceived(ctx context.Context, req dto.ReviewReceivedEvent) error
	RecordReviewReply(ctx context.Context, req dto.ReviewRepliedEvent) error
	RecordProductRemoved(ctx context.Context, req dto.ProductRemovedEvent) error
	List(ctx context.Context, req dto.ListNotificationsRequest) (dto.ListNotificationsResponse, error)
	UnreadCount(ctx context.Context, req dto.GetUnreadCountRequest) (dto.UnreadCountResponse, error)
	MarkRead(ctx context.Context, req dto.MarkNotificationReadRequest) (dto.NotificationResponse, error)
	MarkAllRead(ctx context.Context, req dto.MarkAllNotificationsReadRequest) error
}

var _ NotificationUsecase = &NotificationUsecaseImpl{}

type NotificationUsecaseImpl struct {
	Config *config.Config
	DB     *gorm.DB

	NotificationRepository repository.NotificationRepository
	NotificationPublisher  cache.NotificationPublisher
}

func NewNotificationUsecase(
	Cfg *config.Config,
	DB *gorm.DB,
	NotificationRepository repository.NotificationRepository,
	NotificationPublisher cache.NotificationPublisher,
) *NotificationUsecaseImpl {
	return &NotificationUsecaseImpl{
		Config:                 Cfg,
		DB:                     DB,
		NotificationRepository: NotificationRepository,
		NotificationPublisher:  NotificationPublisher,
	}
}
