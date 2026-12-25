package storage

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/retrykit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ AvatarStorage = &AvatarStorageMwLogger{}

// AvatarStorageMwLogger logs and retries avatar uploads around Next.
type AvatarStorageMwLogger struct {
	Next AvatarStorage
}

// NewAvatarStorageMwLogger wraps next with logging and retry.
func NewAvatarStorageMwLogger(next AvatarStorage) *AvatarStorageMwLogger {
	return &AvatarStorageMwLogger{
		Next: next,
	}
}

// UploadFile stores one avatar object and returns its public URL.
func (c *AvatarStorageMwLogger) UploadFile(ctx context.Context, req dto.S3UploadFileRequest) (url string, err error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	url, err = retrykit.StorageRetryWithData(ctx, func() (string, error) {
		return c.Next.UploadFile(ctx, req)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"key": req.Key,
		"url": url,
	}
	logkit.LogMw(ctx, fields, err)

	return url, err
}
