package repository

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryNotification.go -pkg=mock . NotificationRepository

type NotificationRepository interface {
	Create(ctx context.Context, db *gorm.DB, notification *entity.Notification) error
	FindPageByUserID(ctx context.Context, db *gorm.DB, notificationList *entity.NotificationList, userID int64, cursor pagination.Cursor, hasCursor bool, limit int) error
	CountUnreadByUserID(ctx context.Context, db *gorm.DB, userID int64) (int64, error)
	MarkRead(ctx context.Context, db *gorm.DB, notification *entity.Notification, userID int64) error
	MarkAllRead(ctx context.Context, db *gorm.DB, userID int64) (int64, error)
}

var _ NotificationRepository = &NotificationRepositoryImpl{}

type NotificationRepositoryImpl struct {
	Cfg *config.Config
}

func NewNotificationRepository(cfg *config.Config) *NotificationRepositoryImpl {
	return &NotificationRepositoryImpl{
		Cfg: cfg,
	}
}
