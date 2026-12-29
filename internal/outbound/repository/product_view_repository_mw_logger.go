package repository

import (
	"context"

	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/retrykit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

var _ ProductViewRepository = &ProductViewRepositoryMwLogger{}

type ProductViewRepositoryMwLogger struct {
	Next ProductViewRepository
}

func NewProductViewRepositoryMwLogger(next ProductViewRepository) *ProductViewRepositoryMwLogger {
	return &ProductViewRepositoryMwLogger{
		Next: next,
	}
}

func (r *ProductViewRepositoryMwLogger) Save(ctx context.Context, db *gorm.DB, userID int64, productID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Save(ctx, db, userID, productID)
	})
	telemetry.RecordError(span, err)

	logkit.LogMw(ctx, logrus.Fields{"user_id": userID, "product_id": productID}, err)
	return err
}

func (r *ProductViewRepositoryMwLogger) FindViewedIDs(ctx context.Context, db *gorm.DB, ids *[]int64, userID int64, limit int) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindViewedIDs(ctx, db, ids, userID, limit)
	})
	telemetry.RecordError(span, err)

	logkit.LogMw(ctx, logrus.Fields{"ids": ids, "user_id": userID}, err)
	return err
}

func (r *ProductViewRepositoryMwLogger) FindSimilarIDs(ctx context.Context, db *gorm.DB, ids *[]int64, productID int64, limit int) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindSimilarIDs(ctx, db, ids, productID, limit)
	})
	telemetry.RecordError(span, err)

	logkit.LogMw(ctx, logrus.Fields{"ids": ids, "product_id": productID}, err)
	return err
}

func (r *ProductViewRepositoryMwLogger) FindSuggestedIDs(ctx context.Context, db *gorm.DB, ids *[]int64, userID int64, limit int) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindSuggestedIDs(ctx, db, ids, userID, limit)
	})
	telemetry.RecordError(span, err)

	logkit.LogMw(ctx, logrus.Fields{"ids": ids, "user_id": userID}, err)
	return err
}
