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

var _ ProductReviewRepository = &ProductReviewRepositoryMwLogger{}

type ProductReviewRepositoryMwLogger struct {
	Next ProductReviewRepository
}

func NewProductReviewRepositoryMwLogger(next ProductReviewRepository) *ProductReviewRepositoryMwLogger {
	return &ProductReviewRepositoryMwLogger{
		Next: next,
	}
}

func (r *ProductReviewRepositoryMwLogger) Create(ctx context.Context, db *gorm.DB, review *entity.ProductReview) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Create(ctx, db, review)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"review": review,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *ProductReviewRepositoryMwLogger) Update(ctx context.Context, db *gorm.DB, review *entity.ProductReview) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Update(ctx, db, review)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"review": review,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *ProductReviewRepositoryMwLogger) DeleteByIDAndUserID(ctx context.Context, db *gorm.DB, id int64, userID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.DeleteByIDAndUserID(ctx, db, id, userID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"id":      id,
		"user_id": userID,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *ProductReviewRepositoryMwLogger) FindByIDAndUserID(ctx context.Context, db *gorm.DB, review *entity.ProductReview, id int64, userID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByIDAndUserID(ctx, db, review, id, userID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"id":      id,
		"user_id": userID,
		"review":  review,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *ProductReviewRepositoryMwLogger) CountCompletedPurchase(ctx context.Context, db *gorm.DB, productID int64, userID int64) (int64, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	count, err := retrykit.DBRetryWithData(ctx, func() (int64, error) {
		return r.Next.CountCompletedPurchase(ctx, db, productID, userID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"product_id": productID,
		"user_id":    userID,
		"count":      count,
	}
	logkit.LogMw(ctx, fields, err)
	return count, err
}

func (r *ProductReviewRepositoryMwLogger) FindPageByProductID(ctx context.Context, db *gorm.DB, reviewList *entity.ProductReviewList, productID int64, filter entity.ProductReviewFilter, cursor pagination.Cursor, hasCursor bool, limit int) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindPageByProductID(ctx, db, reviewList, productID, filter, cursor, hasCursor, limit)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"product_id": productID,
		"filter":     filter,
		"reviews":    reviewList,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *ProductReviewRepositoryMwLogger) CountByRating(ctx context.Context, db *gorm.DB, counts *[]entity.ProductReviewRatingCount, productID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.CountByRating(ctx, db, counts, productID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"product_id": productID,
		"counts":     counts,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *ProductReviewRepositoryMwLogger) AttachReviewStats(ctx context.Context, db *gorm.DB, productList *entity.ProductList) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.AttachReviewStats(ctx, db, productList)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"products": productList,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *ProductReviewRepositoryMwLogger) FindStatsByProductID(ctx context.Context, db *gorm.DB, stats *entity.ProductReviewStats, productID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindStatsByProductID(ctx, db, stats, productID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"product_id": productID,
		"stats":      stats,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *ProductReviewRepositoryMwLogger) FindByIDForUpdate(ctx context.Context, db *gorm.DB, review *entity.ProductReview, id int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByIDForUpdate(ctx, db, review, id)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"id": id,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *ProductReviewRepositoryMwLogger) SetReply(ctx context.Context, db *gorm.DB, review *entity.ProductReview) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.SetReply(ctx, db, review)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"id": review.ID,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *ProductReviewRepositoryMwLogger) CreatePhoto(ctx context.Context, db *gorm.DB, photo *entity.ProductReviewPhoto) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.CreatePhoto(ctx, db, photo)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"photo": photo,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *ProductReviewRepositoryMwLogger) DeletePhoto(ctx context.Context, db *gorm.DB, photo *entity.ProductReviewPhoto) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.DeletePhoto(ctx, db, photo)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"photo": photo,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *ProductReviewRepositoryMwLogger) FindPageBySellerID(ctx context.Context, db *gorm.DB, reviewList *entity.ProductReviewList, sellerID int64, unanswered bool, cursor pagination.Cursor, hasCursor bool, limit int) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindPageBySellerID(ctx, db, reviewList, sellerID, unanswered, cursor, hasCursor, limit)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"sellerID": sellerID,
		"count":    len(*reviewList),
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *ProductReviewRepositoryMwLogger) FindByProductIDAndUserID(ctx context.Context, db *gorm.DB, review *entity.ProductReview, productID int64, userID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByProductIDAndUserID(ctx, db, review, productID, userID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"product_id": productID,
		"user_id":    userID,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}
