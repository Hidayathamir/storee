package repository

import (
	"context"
	"time"

	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"github.com/Hidayathamir/storee/pkg/retrykit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

var _ FlashSaleRepository = &FlashSaleRepositoryMwLogger{}

type FlashSaleRepositoryMwLogger struct {
	Next FlashSaleRepository
}

func NewFlashSaleRepositoryMwLogger(next FlashSaleRepository) *FlashSaleRepositoryMwLogger {
	return &FlashSaleRepositoryMwLogger{
		Next: next,
	}
}

func (r *FlashSaleRepositoryMwLogger) Create(ctx context.Context, db *gorm.DB, sale *entity.FlashSale) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Create(ctx, db, sale)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"flash_sale": sale,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *FlashSaleRepositoryMwLogger) Update(ctx context.Context, db *gorm.DB, sale *entity.FlashSale) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Update(ctx, db, sale)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"flash_sale": sale,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *FlashSaleRepositoryMwLogger) Delete(ctx context.Context, db *gorm.DB, sale *entity.FlashSale) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Delete(ctx, db, sale)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"flash_sale": sale,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *FlashSaleRepositoryMwLogger) FindByID(ctx context.Context, db *gorm.DB, sale *entity.FlashSale, id int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByID(ctx, db, sale, id)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"id":         id,
		"flash_sale": sale,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *FlashSaleRepositoryMwLogger) FindByIDForUpdate(ctx context.Context, db *gorm.DB, sale *entity.FlashSale, id int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByIDForUpdate(ctx, db, sale, id)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"id":         id,
		"flash_sale": sale,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *FlashSaleRepositoryMwLogger) FindPage(ctx context.Context, db *gorm.DB, saleList *entity.FlashSaleList, sellerID *int64, cursor pagination.Cursor, hasCursor bool, limit int) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindPage(ctx, db, saleList, sellerID, cursor, hasCursor, limit)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"count": len(*saleList),
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *FlashSaleRepositoryMwLogger) RedeemFlash(ctx context.Context, db *gorm.DB, linkID int64, quantity int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.RedeemFlash(ctx, db, linkID, quantity)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"flash_sale_variant_id": linkID,
		"quantity":              quantity,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *FlashSaleRepositoryMwLogger) AttachActiveForVariants(ctx context.Context, db *gorm.DB, variantList *entity.ProductVariantList, now time.Time) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.AttachActiveForVariants(ctx, db, variantList, now)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"count": len(*variantList),
		"now":   now,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *FlashSaleRepositoryMwLogger) AttachActiveForProducts(ctx context.Context, db *gorm.DB, productList *entity.ProductList, now time.Time) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.AttachActiveForProducts(ctx, db, productList, now)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"count": len(*productList),
		"now":   now,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *FlashSaleRepositoryMwLogger) AttachActiveForVariantsForUpdate(ctx context.Context, db *gorm.DB, variantList *entity.ProductVariantList, now time.Time) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.AttachActiveForVariantsForUpdate(ctx, db, variantList, now)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"count": len(*variantList),
		"now":   now,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *FlashSaleRepositoryMwLogger) FindActiveByVariantIDForUpdate(ctx context.Context, db *gorm.DB, variant *entity.ProductVariant, variantID int64, now time.Time) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindActiveByVariantIDForUpdate(ctx, db, variant, variantID, now)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"variant_id": variantID,
		"variant":    variant,
		"now":        now,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *FlashSaleRepositoryMwLogger) ReleaseFlash(ctx context.Context, db *gorm.DB, linkID int64, quantity int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.ReleaseFlash(ctx, db, linkID, quantity)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"flash_sale_variant_id": linkID,
		"quantity":              quantity,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *FlashSaleRepositoryMwLogger) FindOverlapping(ctx context.Context, db *gorm.DB, variantIDs *[]int64, sale entity.FlashSale) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindOverlapping(ctx, db, variantIDs, sale)
	})
	telemetry.RecordError(span, err)

	logkit.LogMw(ctx, logrus.Fields{"variant_ids": variantIDs, "sale": sale}, err)
	return err
}
