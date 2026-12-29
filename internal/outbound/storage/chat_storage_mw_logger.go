package storage

import (
	"context"

	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/retrykit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ ChatStorage = &ChatStorageMwLogger{}

// ChatStorageMwLogger logs and retries chat photo transfers around Next.
type ChatStorageMwLogger struct {
	Next ChatStorage
}

// NewChatStorageMwLogger wraps next with logging and retry.
func NewChatStorageMwLogger(next ChatStorage) *ChatStorageMwLogger {
	return &ChatStorageMwLogger{
		Next: next,
	}
}

// UploadPhoto logs the size, because photos are private.
func (c *ChatStorageMwLogger) UploadPhoto(ctx context.Context, key string, data []byte) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.StorageRetry(ctx, func() error {
		return c.Next.UploadPhoto(ctx, key, data)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"count": len(data),
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

// DownloadPhoto logs the size, because photos are private.
func (c *ChatStorageMwLogger) DownloadPhoto(ctx context.Context, key string) ([]byte, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	data, err := retrykit.StorageRetryWithData(ctx, func() ([]byte, error) {
		return c.Next.DownloadPhoto(ctx, key)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"count": len(data),
	}
	logkit.LogMw(ctx, fields, err)
	return data, err
}
