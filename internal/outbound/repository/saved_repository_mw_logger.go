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

var _ SavedRepository = &SavedRepositoryMwLogger{}

type SavedRepositoryMwLogger struct {
	Next SavedRepository
}

func NewSavedRepositoryMwLogger(next SavedRepository) *SavedRepositoryMwLogger {
	return &SavedRepositoryMwLogger{
		Next: next,
	}
}

func (r *SavedRepositoryMwLogger) Create(ctx context.Context, db *gorm.DB, savedPost *entity.SavedPost) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Create(ctx, db, savedPost)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"savedPost": savedPost,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *SavedRepositoryMwLogger) DeleteByUserIDAndImageID(ctx context.Context, db *gorm.DB, userID int64, imageID int64) (int64, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	deleted, err := retrykit.DBRetryWithData(ctx, func() (int64, error) {
		return r.Next.DeleteByUserIDAndImageID(ctx, db, userID, imageID)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"userID":  userID,
		"imageID": imageID,
		"deleted": deleted,
	}
	logkit.LogMw(ctx, fields, err)

	return deleted, err
}

func (r *SavedRepositoryMwLogger) FindImagesByUserID(ctx context.Context, db *gorm.DB, savedImageList *entity.SavedImageList, userID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindImagesByUserID(ctx, db, savedImageList, userID, cursorCreatedAt, cursorID, limit)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"savedImageList": savedImageList,
		"userID":         userID,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}
