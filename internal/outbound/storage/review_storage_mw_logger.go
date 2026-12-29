package storage

import (
	"context"

	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/retrykit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ ReviewStorage = &ReviewStorageMwLogger{}

// ReviewStorageMwLogger logs and retries review photo transfers around Next.
type ReviewStorageMwLogger struct {
	Next ReviewStorage
}

// NewReviewStorageMwLogger wraps next with logging and retry.
func NewReviewStorageMwLogger(next ReviewStorage) *ReviewStorageMwLogger {
	return &ReviewStorageMwLogger{
		Next: next,
	}
}

func (c *ReviewStorageMwLogger) UploadPhoto(ctx context.Context, key string, data []byte) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.StorageRetry(ctx, func() error {
		return c.Next.UploadPhoto(ctx, key, data)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"key":   key,
		"count": len(data),
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (c *ReviewStorageMwLogger) DeletePhoto(ctx context.Context, key string) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.StorageRetry(ctx, func() error {
		return c.Next.DeletePhoto(ctx, key)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"key": key,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}
