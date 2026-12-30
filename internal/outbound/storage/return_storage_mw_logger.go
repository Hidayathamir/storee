package storage

import (
	"context"

	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/retrykit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ ReturnStorage = &ReturnStorageMwLogger{}

// ReturnStorageMwLogger logs and retries return photo transfers around Next.
type ReturnStorageMwLogger struct {
	Next ReturnStorage
}

// NewReturnStorageMwLogger wraps next with logging and retry.
func NewReturnStorageMwLogger(next ReturnStorage) *ReturnStorageMwLogger {
	return &ReturnStorageMwLogger{
		Next: next,
	}
}

// UploadPhoto logs the size, because photos are private.
func (r *ReturnStorageMwLogger) UploadPhoto(ctx context.Context, key string, data []byte) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.StorageRetry(ctx, func() error {
		return r.Next.UploadPhoto(ctx, key, data)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"count": len(data),
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

// DownloadPhoto logs the size, because photos are private.
func (r *ReturnStorageMwLogger) DownloadPhoto(ctx context.Context, key string) ([]byte, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	data, err := retrykit.StorageRetryWithData(ctx, func() ([]byte, error) {
		return r.Next.DownloadPhoto(ctx, key)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"count": len(data),
	}
	logkit.LogMw(ctx, fields, err)
	return data, err
}
