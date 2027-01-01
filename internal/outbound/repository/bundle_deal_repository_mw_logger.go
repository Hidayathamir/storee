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

var _ BundleDealRepository = &BundleDealRepositoryMwLogger{}

type BundleDealRepositoryMwLogger struct {
	Next BundleDealRepository
}

func NewBundleDealRepositoryMwLogger(next BundleDealRepository) *BundleDealRepositoryMwLogger {
	return &BundleDealRepositoryMwLogger{
		Next: next,
	}
}

func (r *BundleDealRepositoryMwLogger) Create(ctx context.Context, db *gorm.DB, deal *entity.BundleDeal) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Create(ctx, db, deal)
	})
	telemetry.RecordError(span, err)

	logkit.LogMw(ctx, logrus.Fields{"deal": deal}, err)
	return err
}

func (r *BundleDealRepositoryMwLogger) FindByIDForUpdate(ctx context.Context, db *gorm.DB, deal *entity.BundleDeal, id int64, sellerID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByIDForUpdate(ctx, db, deal, id, sellerID)
	})
	telemetry.RecordError(span, err)

	logkit.LogMw(ctx, logrus.Fields{"id": id, "seller_id": sellerID, "deal": deal}, err)
	return err
}

func (r *BundleDealRepositoryMwLogger) Update(ctx context.Context, db *gorm.DB, deal *entity.BundleDeal) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Update(ctx, db, deal)
	})
	telemetry.RecordError(span, err)

	logkit.LogMw(ctx, logrus.Fields{"deal": deal}, err)
	return err
}

func (r *BundleDealRepositoryMwLogger) Delete(ctx context.Context, db *gorm.DB, id int64, sellerID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Delete(ctx, db, id, sellerID)
	})
	telemetry.RecordError(span, err)

	logkit.LogMw(ctx, logrus.Fields{"id": id, "seller_id": sellerID}, err)
	return err
}

func (r *BundleDealRepositoryMwLogger) FindBySellerID(ctx context.Context, db *gorm.DB, dealList *entity.BundleDealList, sellerID int64, limit int) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindBySellerID(ctx, db, dealList, sellerID, limit)
	})
	telemetry.RecordError(span, err)

	logkit.LogMw(ctx, logrus.Fields{"seller_id": sellerID, "count": len(*dealList)}, err)
	return err
}

func (r *BundleDealRepositoryMwLogger) FindActive(ctx context.Context, db *gorm.DB, dealList *entity.BundleDealList, productIDs []int64, now time.Time) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindActive(ctx, db, dealList, productIDs, now)
	})
	telemetry.RecordError(span, err)

	logkit.LogMw(ctx, logrus.Fields{"product_ids": productIDs, "deal_list": dealList}, err)
	return err
}

func (r *BundleDealRepositoryMwLogger) FindOverlapping(ctx context.Context, db *gorm.DB, productIDs *[]int64, deal entity.BundleDeal) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindOverlapping(ctx, db, productIDs, deal)
	})
	telemetry.RecordError(span, err)

	logkit.LogMw(ctx, logrus.Fields{"product_ids": productIDs, "deal": deal}, err)
	return err
}
