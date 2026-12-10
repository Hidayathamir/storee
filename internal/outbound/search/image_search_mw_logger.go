package search

import (
	"context"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/retrykit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ ImageSearch = &ImageSearchMwLogger{}

type ImageSearchMwLogger struct {
	Next ImageSearch
}

func NewImageSearchMwLogger(next ImageSearch) *ImageSearchMwLogger {
	return &ImageSearchMwLogger{
		Next: next,
	}
}

func (i *ImageSearchMwLogger) IndexImage(ctx context.Context, document *dto.ImageDocument) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.SearchRetry(ctx, func() error {
		return i.Next.IndexImage(ctx, document)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"document": document,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (i *ImageSearchMwLogger) SearchImages(ctx context.Context, imageList *entity.ImageList, cursorCreatedAt time.Time, cursorID int64, limit int) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.SearchRetry(ctx, func() error {
		return i.Next.SearchImages(ctx, imageList, cursorCreatedAt, cursorID, limit)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"imageList": imageList,
		"limit":     limit,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (i *ImageSearchMwLogger) SearchImagesByCaption(ctx context.Context, imageList *entity.ImageList, query string, cursorCreatedAt time.Time, cursorID int64, limit int) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.SearchRetry(ctx, func() error {
		return i.Next.SearchImagesByCaption(ctx, imageList, query, cursorCreatedAt, cursorID, limit)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"imageList": imageList,
		"query":     query,
		"limit":     limit,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (i *ImageSearchMwLogger) DeleteImage(ctx context.Context, id int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.SearchRetry(ctx, func() error {
		return i.Next.DeleteImage(ctx, id)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"id": id,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}
