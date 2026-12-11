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

var _ WishlistRepository = &WishlistRepositoryMwLogger{}

type WishlistRepositoryMwLogger struct {
	Next WishlistRepository
}

func NewWishlistRepositoryMwLogger(next WishlistRepository) *WishlistRepositoryMwLogger {
	return &WishlistRepositoryMwLogger{
		Next: next,
	}
}

func (r *WishlistRepositoryMwLogger) Create(ctx context.Context, db *gorm.DB, item *entity.WishlistItem) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Create(ctx, db, item)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"item": item,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *WishlistRepositoryMwLogger) DeleteByUserIDAndProductID(ctx context.Context, db *gorm.DB, userID int64, productID int64) (int64, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	deleted, err := retrykit.DBRetryWithData(ctx, func() (int64, error) {
		return r.Next.DeleteByUserIDAndProductID(ctx, db, userID, productID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"user_id":    userID,
		"product_id": productID,
		"deleted":    deleted,
	}
	logkit.LogMw(ctx, fields, err)
	return deleted, err
}

func (r *WishlistRepositoryMwLogger) FindByUserIDAndProductID(ctx context.Context, db *gorm.DB, item *entity.WishlistItem, userID int64, productID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByUserIDAndProductID(ctx, db, item, userID, productID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"user_id":    userID,
		"product_id": productID,
		"item":       item,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *WishlistRepositoryMwLogger) FindPageByUserID(ctx context.Context, db *gorm.DB, itemList *entity.WishlistItemList, userID int64, cursor pagination.Cursor, hasCursor bool, limit int) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindPageByUserID(ctx, db, itemList, userID, cursor, hasCursor, limit)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"user_id": userID,
		"items":   itemList,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}
