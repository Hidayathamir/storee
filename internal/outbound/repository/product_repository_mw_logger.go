package repository

import (
	"context"

	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"github.com/Hidayathamir/storee/pkg/retrykit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

var _ ProductRepository = &ProductRepositoryMwLogger{}

type ProductRepositoryMwLogger struct {
	Next ProductRepository
}

func NewProductRepositoryMwLogger(next ProductRepository) *ProductRepositoryMwLogger {
	return &ProductRepositoryMwLogger{
		Next: next,
	}
}

func (r *ProductRepositoryMwLogger) Create(ctx context.Context, db *gorm.DB, product *entity.Product) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Create(ctx, db, product)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"product": product,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *ProductRepositoryMwLogger) Update(ctx context.Context, db *gorm.DB, product *entity.Product) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Update(ctx, db, product)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"product": product,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *ProductRepositoryMwLogger) Delete(ctx context.Context, db *gorm.DB, product *entity.Product) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Delete(ctx, db, product)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"product": product,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *ProductRepositoryMwLogger) FindByID(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByID(ctx, db, product, id)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"id":      id,
		"product": product,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *ProductRepositoryMwLogger) FindByIDForUpdate(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByIDForUpdate(ctx, db, product, id)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"id":      id,
		"product": product,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *ProductRepositoryMwLogger) FindPage(ctx context.Context, db *gorm.DB, productList *entity.ProductList, categoryID *int64, sellerID *int64, status string, onSale bool, cursor pagination.Cursor, hasCursor bool, limit int) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindPage(ctx, db, productList, categoryID, sellerID, status, onSale, cursor, hasCursor, limit)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"category_id": categoryID,
		"status":      status,
		"on_sale":     onSale,
		"has_cursor":  hasCursor,
		"limit":       limit,
		"count":       len(*productList),
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *ProductRepositoryMwLogger) AttachMinPrices(ctx context.Context, db *gorm.DB, productList *entity.ProductList) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.AttachMinPrices(ctx, db, productList)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"count": len(*productList),
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *ProductRepositoryMwLogger) ReplaceImages(ctx context.Context, db *gorm.DB, productID int64, images []entity.ProductImage) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.ReplaceImages(ctx, db, productID, images)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"product_id": productID,
		"images":     images,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *ProductRepositoryMwLogger) DeleteImageByID(ctx context.Context, db *gorm.DB, imageID int64, productID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.DeleteImageByID(ctx, db, imageID, productID)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"image_id":   imageID,
		"product_id": productID,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *ProductRepositoryMwLogger) IsImageKeyUsed(ctx context.Context, db *gorm.DB, used *bool, key string) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.IsImageKeyUsed(ctx, db, used, key)
	})
	telemetry.RecordError(span, err)

	logkit.LogMw(ctx, logrus.Fields{"used": *used}, err)

	return err
}

func (r *ProductRepositoryMwLogger) DeleteImageByURL(ctx context.Context, db *gorm.DB, imageURL string, productID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.DeleteImageByURL(ctx, db, imageURL, productID)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"image_url":  imageURL,
		"product_id": productID,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *ProductRepositoryMwLogger) FindByIDs(ctx context.Context, db *gorm.DB, productList *entity.ProductList, ids []int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByIDs(ctx, db, productList, ids)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"count": len(ids),
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *ProductRepositoryMwLogger) AttachSellers(ctx context.Context, db *gorm.DB, productList *entity.ProductList) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.AttachSellers(ctx, db, productList)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"count": len(*productList),
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *ProductRepositoryMwLogger) CountBySellerID(ctx context.Context, db *gorm.DB, sellerID int64) (int64, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	total, err := retrykit.DBRetryWithData(ctx, func() (int64, error) {
		return r.Next.CountBySellerID(ctx, db, sellerID)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"seller_id": sellerID,
		"total":     total,
	}
	logkit.LogMw(ctx, fields, err)

	return total, err
}

func (r *ProductRepositoryMwLogger) ChangeStatusOfSeller(ctx context.Context, db *gorm.DB, ids *[]int64, sellerID int64, from string, to string) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.ChangeStatusOfSeller(ctx, db, ids, sellerID, from, to)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"seller_id": sellerID,
		"to":        to,
		"count":     len(*ids),
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *ProductRepositoryMwLogger) LockSeller(ctx context.Context, db *gorm.DB, banned *bool, sellerID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.LockSeller(ctx, db, banned, sellerID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"seller_id": sellerID,
		"banned":    *banned,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *ProductRepositoryMwLogger) AddSold(ctx context.Context, db *gorm.DB, productID int64, quantity int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.AddSold(ctx, db, productID, quantity)
	})
	telemetry.RecordError(span, err)

	logkit.LogMw(ctx, logrus.Fields{"product_id": productID, "quantity": quantity}, err)
	return err
}

func (r *ProductRepositoryMwLogger) SetStatus(ctx context.Context, db *gorm.DB, productID int64, status string, removedReason string) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.SetStatus(ctx, db, productID, status, removedReason)
	})
	telemetry.RecordError(span, err)

	logkit.LogMw(ctx, logrus.Fields{"product_id": productID, "status": status, "removed_reason": removedReason}, err)
	return err
}
