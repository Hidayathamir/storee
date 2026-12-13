package storage

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/retrykit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ ProductStorage = &ProductStorageMwLogger{}

type ProductStorageMwLogger struct {
	Next ProductStorage
}

func NewProductStorageMwLogger(next ProductStorage) *ProductStorageMwLogger {
	return &ProductStorageMwLogger{
		Next: next,
	}
}

func (c *ProductStorageMwLogger) UploadFile(ctx context.Context, req dto.S3UploadFileRequest) (url string, err error) {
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

func (c *ProductStorageMwLogger) PresignUploadFile(ctx context.Context, req dto.S3PresignUploadRequest) (dto.S3PresignUploadResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := retrykit.StorageRetryWithData(ctx, func() (dto.S3PresignUploadResponse, error) {
		return c.Next.PresignUploadFile(ctx, req)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"key": req.Key,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (c *ProductStorageMwLogger) ObjectExists(ctx context.Context, req dto.S3ObjectExistsRequest) (dto.S3ObjectExistsResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := retrykit.StorageRetryWithData(ctx, func() (dto.S3ObjectExistsResponse, error) {
		return c.Next.ObjectExists(ctx, req)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"key":    req.Key,
		"exists": res.Exists,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (c *ProductStorageMwLogger) DeleteObject(ctx context.Context, req dto.S3DeleteObjectRequest) (dto.S3DeleteObjectResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := retrykit.StorageRetryWithData(ctx, func() (dto.S3DeleteObjectResponse, error) {
		return c.Next.DeleteObject(ctx, req)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"bucket":  req.Bucket,
		"key":     req.Key,
		"deleted": res.Deleted,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}
