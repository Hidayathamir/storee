package repository

import (
	"context"

	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"github.com/Hidayathamir/storee/pkg/retrykit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

var _ NotificationRepository = &NotificationRepositoryMwLogger{}

type NotificationRepositoryMwLogger struct {
	Next NotificationRepository
}

func NewNotificationRepositoryMwLogger(next NotificationRepository) *NotificationRepositoryMwLogger {
	return &NotificationRepositoryMwLogger{
		Next: next,
	}
}

func (r *NotificationRepositoryMwLogger) Create(ctx context.Context, db *gorm.DB, notification *entity.Notification) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Create(ctx, db, notification)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"notification": notification,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *NotificationRepositoryMwLogger) FindPageByUserID(ctx context.Context, db *gorm.DB, notificationList *entity.NotificationList, userID int64, cursor pagination.Cursor, hasCursor bool, limit int) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindPageByUserID(ctx, db, notificationList, userID, cursor, hasCursor, limit)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"user_id":       userID,
		"notifications": notificationList,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *NotificationRepositoryMwLogger) CountUnreadByUserID(ctx context.Context, db *gorm.DB, userID int64) (int64, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	count, err := retrykit.DBRetryWithData(ctx, func() (int64, error) {
		return r.Next.CountUnreadByUserID(ctx, db, userID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"user_id": userID,
		"count":   count,
	}
	logkit.LogMw(ctx, fields, err)
	return count, err
}

func (r *NotificationRepositoryMwLogger) MarkRead(ctx context.Context, db *gorm.DB, notification *entity.Notification, userID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.MarkRead(ctx, db, notification, userID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"notification": notification,
		"user_id":      userID,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *NotificationRepositoryMwLogger) MarkAllRead(ctx context.Context, db *gorm.DB, userID int64) (int64, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	updated, err := retrykit.DBRetryWithData(ctx, func() (int64, error) {
		return r.Next.MarkAllRead(ctx, db, userID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"user_id": userID,
		"updated": updated,
	}
	logkit.LogMw(ctx, fields, err)
	return updated, err
}
