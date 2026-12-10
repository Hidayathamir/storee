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

var _ ImageTagRepository = &ImageTagRepositoryMwLogger{}

type ImageTagRepositoryMwLogger struct {
	Next ImageTagRepository
}

func NewImageTagRepositoryMwLogger(next ImageTagRepository) *ImageTagRepositoryMwLogger {
	return &ImageTagRepositoryMwLogger{
		Next: next,
	}
}

func (r *ImageTagRepositoryMwLogger) ReplaceImageTags(ctx context.Context, db *gorm.DB, imageID int64, tagList entity.ImageTagList) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.ReplaceImageTags(ctx, db, imageID, tagList)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"image":    imageID,
		"tag_list": tagList,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *ImageTagRepositoryMwLogger) DeleteByImageID(ctx context.Context, db *gorm.DB, imageID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.DeleteByImageID(ctx, db, imageID)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"image": imageID,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *ImageTagRepositoryMwLogger) FindByImageID(ctx context.Context, db *gorm.DB, tagList *entity.ImageTagList, imageID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByImageID(ctx, db, tagList, imageID)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"image":    imageID,
		"tag_list": tagList,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *ImageTagRepositoryMwLogger) FindImagesByTaggedUserID(ctx context.Context, db *gorm.DB, imageList *entity.ImageList, taggedUserID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindImagesByTaggedUserID(ctx, db, imageList, taggedUserID, cursorCreatedAt, cursorID, limit)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"image_list": imageList,
		"user":       taggedUserID,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}
