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

var _ HashtagRepository = &HashtagRepositoryMwLogger{}

type HashtagRepositoryMwLogger struct {
	Next HashtagRepository
}

func NewHashtagRepositoryMwLogger(next HashtagRepository) *HashtagRepositoryMwLogger {
	return &HashtagRepositoryMwLogger{
		Next: next,
	}
}

func (r *HashtagRepositoryMwLogger) UpsertByNames(ctx context.Context, db *gorm.DB, hashtagList *entity.HashtagList) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.UpsertByNames(ctx, db, hashtagList)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"hashtag_list": hashtagList,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *HashtagRepositoryMwLogger) FindByName(ctx context.Context, db *gorm.DB, hashtag *entity.Hashtag, name string) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByName(ctx, db, hashtag, name)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"hashtag": hashtag,
		"name":    name,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *HashtagRepositoryMwLogger) ReplaceImageHashtags(ctx context.Context, db *gorm.DB, imageID int64, hashtagIDs []int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.ReplaceImageHashtags(ctx, db, imageID, hashtagIDs)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"image_id":    imageID,
		"hashtag_ids": hashtagIDs,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *HashtagRepositoryMwLogger) DeleteImageHashtagsByImageID(ctx context.Context, db *gorm.DB, imageID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.DeleteImageHashtagsByImageID(ctx, db, imageID)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"image_id": imageID,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *HashtagRepositoryMwLogger) FindImagesByHashtagID(ctx context.Context, db *gorm.DB, imageList *entity.ImageList, hashtagID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindImagesByHashtagID(ctx, db, imageList, hashtagID, cursorCreatedAt, cursorID, limit)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"image_list": imageList,
		"hashtag":    hashtagID,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}
