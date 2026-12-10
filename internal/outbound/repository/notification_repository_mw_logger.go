package repository

import (
	"context"
	"time"

	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/logkit"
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

func (r *NotificationRepositoryMwLogger) FindByID(ctx context.Context, db *gorm.DB, notification *entity.Notification, id int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByID(ctx, db, notification, id)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"id": id,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *NotificationRepositoryMwLogger) FindByUserID(ctx context.Context, db *gorm.DB, notificationList *entity.NotificationList, userID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByUserID(ctx, db, notificationList, userID, cursorCreatedAt, cursorID, limit)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"user_id": userID,
		"limit":   limit,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *NotificationRepositoryMwLogger) MarkReadByID(ctx context.Context, db *gorm.DB, userID int64, notificationID int64) (int64, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	count, err := retrykit.DBRetryWithData(ctx, func() (int64, error) {
		return r.Next.MarkReadByID(ctx, db, userID, notificationID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"user_id":         userID,
		"notification_id": notificationID,
	}
	logkit.LogMw(ctx, fields, err)
	return count, err
}

func (r *NotificationRepositoryMwLogger) MarkAllReadByUserID(ctx context.Context, db *gorm.DB, userID int64) (int64, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	count, err := retrykit.DBRetryWithData(ctx, func() (int64, error) {
		return r.Next.MarkAllReadByUserID(ctx, db, userID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"user_id": userID,
	}
	logkit.LogMw(ctx, fields, err)
	return count, err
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
	}
	logkit.LogMw(ctx, fields, err)
	return count, err
}

func (r *NotificationRepositoryMwLogger) FindMentionedUserIDsBySource(ctx context.Context, db *gorm.DB, sourceType string, sourceID int64) ([]int64, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	userIDs, err := retrykit.DBRetryWithData(ctx, func() ([]int64, error) {
		return r.Next.FindMentionedUserIDsBySource(ctx, db, sourceType, sourceID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"source_type": sourceType,
		"source_id":   sourceID,
	}
	logkit.LogMw(ctx, fields, err)
	return userIDs, err
}

func (r *NotificationRepositoryMwLogger) CreateMentionIfAbsent(ctx context.Context, db *gorm.DB, notification *entity.Notification) (bool, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	inserted, err := retrykit.DBRetryWithData(ctx, func() (bool, error) {
		return r.Next.CreateMentionIfAbsent(ctx, db, notification)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"notification": notification,
	}
	logkit.LogMw(ctx, fields, err)
	return inserted, err
}

func (r *NotificationRepositoryMwLogger) DeleteMentionsExceptUsers(ctx context.Context, db *gorm.DB, sourceType string, sourceID int64, keepUserIDs []int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.DeleteMentionsExceptUsers(ctx, db, sourceType, sourceID, keepUserIDs)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"source_type": sourceType,
		"source_id":   sourceID,
		"keep_users":  keepUserIDs,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *NotificationRepositoryMwLogger) FindTaggedUserIDsByImageID(ctx context.Context, db *gorm.DB, imageID int64) ([]int64, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	userIDs, err := retrykit.DBRetryWithData(ctx, func() ([]int64, error) {
		return r.Next.FindTaggedUserIDsByImageID(ctx, db, imageID)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"image":    imageID,
		"user_ids": userIDs,
	}
	logkit.LogMw(ctx, fields, err)

	return userIDs, err
}

func (r *NotificationRepositoryMwLogger) CreateTagIfAbsent(ctx context.Context, db *gorm.DB, notification *entity.Notification) (bool, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	inserted, err := retrykit.DBRetryWithData(ctx, func() (bool, error) {
		return r.Next.CreateTagIfAbsent(ctx, db, notification)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"notification": notification,
		"inserted":     inserted,
	}
	logkit.LogMw(ctx, fields, err)

	return inserted, err
}

func (r *NotificationRepositoryMwLogger) DeleteTagsExceptUsers(ctx context.Context, db *gorm.DB, imageID int64, keepUserIDs []int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.DeleteTagsExceptUsers(ctx, db, imageID, keepUserIDs)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"image":         imageID,
		"keep_user_ids": keepUserIDs,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}
