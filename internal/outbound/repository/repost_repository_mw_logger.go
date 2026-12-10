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

var _ RepostRepository = &RepostRepositoryMwLogger{}

type RepostRepositoryMwLogger struct {
	Next RepostRepository
}

func NewRepostRepositoryMwLogger(next RepostRepository) *RepostRepositoryMwLogger {
	return &RepostRepositoryMwLogger{
		Next: next,
	}
}

func (r *RepostRepositoryMwLogger) Create(ctx context.Context, db *gorm.DB, repost *entity.Repost) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Create(ctx, db, repost)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"repost": repost,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *RepostRepositoryMwLogger) DeleteByUserIDAndImageID(ctx context.Context, db *gorm.DB, userID int64, imageID int64) (int64, error) {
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

func (r *RepostRepositoryMwLogger) FindImagesByUserID(ctx context.Context, db *gorm.DB, imageList *entity.ImageActivityList, userID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindImagesByUserID(ctx, db, imageList, userID, cursorCreatedAt, cursorID, limit)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"imageList": imageList,
		"userID":    userID,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *RepostRepositoryMwLogger) FindImagesByFollowerID(ctx context.Context, db *gorm.DB, imageList *entity.ImageActivityList, followerID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindImagesByFollowerID(ctx, db, imageList, followerID, cursorCreatedAt, cursorID, limit)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"imageList":  imageList,
		"followerID": followerID,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *RepostRepositoryMwLogger) FindRepostedImagesByUserID(ctx context.Context, db *gorm.DB, imageList *entity.ImageActivityList, userID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindRepostedImagesByUserID(ctx, db, imageList, userID, cursorCreatedAt, cursorID, limit)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"imageList": imageList,
		"userID":    userID,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}
