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

var _ ProductVariantRepository = &ProductVariantRepositoryMwLogger{}

type ProductVariantRepositoryMwLogger struct {
	Next ProductVariantRepository
}

func NewProductVariantRepositoryMwLogger(next ProductVariantRepository) *ProductVariantRepositoryMwLogger {
	return &ProductVariantRepositoryMwLogger{
		Next: next,
	}
}

func (r *ProductVariantRepositoryMwLogger) Create(ctx context.Context, db *gorm.DB, variant *entity.ProductVariant) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Create(ctx, db, variant)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"variant": variant,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *ProductVariantRepositoryMwLogger) Update(ctx context.Context, db *gorm.DB, variant *entity.ProductVariant) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Update(ctx, db, variant)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"variant": variant,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *ProductVariantRepositoryMwLogger) ReplaceOptions(ctx context.Context, db *gorm.DB, variantID int64, options []entity.ProductVariantOption) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.ReplaceOptions(ctx, db, variantID, options)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"variant_id": variantID,
		"options":    options,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *ProductVariantRepositoryMwLogger) Delete(ctx context.Context, db *gorm.DB, variant *entity.ProductVariant) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Delete(ctx, db, variant)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"variant": variant,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *ProductVariantRepositoryMwLogger) FindByID(ctx context.Context, db *gorm.DB, variant *entity.ProductVariant, id int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByID(ctx, db, variant, id)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"id":      id,
		"variant": variant,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *ProductVariantRepositoryMwLogger) FindByIDForUpdate(ctx context.Context, db *gorm.DB, variant *entity.ProductVariant, id int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByIDForUpdate(ctx, db, variant, id)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"id":      id,
		"variant": variant,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *ProductVariantRepositoryMwLogger) FindByProductID(ctx context.Context, db *gorm.DB, variantList *entity.ProductVariantList, productID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByProductID(ctx, db, variantList, productID)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"product_id": productID,
		"count":      len(*variantList),
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *ProductVariantRepositoryMwLogger) FindMinPriceByProductID(ctx context.Context, db *gorm.DB, productID int64) (int64, bool, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	price, err := retrykit.DBRetryWithData(ctx, func() (struct {
		Price int64
		Found bool
	}, error,
	) {
		p, f, e := r.Next.FindMinPriceByProductID(ctx, db, productID)
		return struct {
			Price int64
			Found bool
		}{Price: p, Found: f}, e
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"product_id": productID,
		"price":      price.Price,
		"found":      price.Found,
	}
	logkit.LogMw(ctx, fields, err)

	return price.Price, price.Found, err
}

func (r *ProductVariantRepositoryMwLogger) DecrementStock(ctx context.Context, db *gorm.DB, variantID int64, quantity int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.DecrementStock(ctx, db, variantID, quantity)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"variant_id": variantID,
		"quantity":   quantity,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *ProductVariantRepositoryMwLogger) DeleteByProductID(ctx context.Context, db *gorm.DB, productID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.DeleteByProductID(ctx, db, productID)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"product_id": productID,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *ProductVariantRepositoryMwLogger) IncrementStock(ctx context.Context, db *gorm.DB, variantID int64, quantity int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.IncrementStock(ctx, db, variantID, quantity)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"variant_id": variantID,
		"quantity":   quantity,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}
