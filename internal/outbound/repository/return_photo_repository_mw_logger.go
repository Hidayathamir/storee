package repository

import (
	"context"

	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/retrykit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

var _ ReturnPhotoRepository = &ReturnPhotoRepositoryMwLogger{}

type ReturnPhotoRepositoryMwLogger struct {
	Next ReturnPhotoRepository
}

func NewReturnPhotoRepositoryMwLogger(next ReturnPhotoRepository) *ReturnPhotoRepositoryMwLogger {
	return &ReturnPhotoRepositoryMwLogger{Next: next}
}

func (r *ReturnPhotoRepositoryMwLogger) Create(ctx context.Context, db *gorm.DB, photo *entity.OrderReturnPhoto) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Create(ctx, db, photo)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"order_id": photo.OrderID,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *ReturnPhotoRepositoryMwLogger) CountByOrderID(ctx context.Context, db *gorm.DB, orderID int64) (int64, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	count, err := retrykit.DBRetryWithData(ctx, func() (int64, error) {
		return r.Next.CountByOrderID(ctx, db, orderID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"order_id": orderID,
		"count":    count,
	}
	logkit.LogMw(ctx, fields, err)
	return count, err
}

func (r *ReturnPhotoRepositoryMwLogger) FindByIDAndOrderID(ctx context.Context, db *gorm.DB, photo *entity.OrderReturnPhoto, id int64, orderID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByIDAndOrderID(ctx, db, photo, id, orderID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"id":       id,
		"order_id": orderID,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}
