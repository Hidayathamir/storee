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

var _ CartRepository = &CartRepositoryMwLogger{}

type CartRepositoryMwLogger struct {
	Next CartRepository
}

func NewCartRepositoryMwLogger(next CartRepository) *CartRepositoryMwLogger {
	return &CartRepositoryMwLogger{
		Next: next,
	}
}

func (r *CartRepositoryMwLogger) FindOrCreateByUserID(ctx context.Context, db *gorm.DB, cart *entity.Cart, userID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindOrCreateByUserID(ctx, db, cart, userID)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"user_id": userID,
		"cart":    cart,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *CartRepositoryMwLogger) FindByUserID(ctx context.Context, db *gorm.DB, cart *entity.Cart, userID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByUserID(ctx, db, cart, userID)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"user_id": userID,
		"cart":    cart,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *CartRepositoryMwLogger) FindItemByID(ctx context.Context, db *gorm.DB, item *entity.CartItem, id int64, userID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindItemByID(ctx, db, item, id, userID)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"id":      id,
		"user_id": userID,
		"item":    item,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *CartRepositoryMwLogger) FindItemByCartAndVariant(ctx context.Context, db *gorm.DB, item *entity.CartItem, cartID int64, variantID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindItemByCartAndVariant(ctx, db, item, cartID, variantID)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"cart_id":    cartID,
		"variant_id": variantID,
		"item":       item,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *CartRepositoryMwLogger) UpsertItem(ctx context.Context, db *gorm.DB, item *entity.CartItem) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.UpsertItem(ctx, db, item)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"item": item,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *CartRepositoryMwLogger) UpdateItem(ctx context.Context, db *gorm.DB, item *entity.CartItem) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.UpdateItem(ctx, db, item)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"item": item,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *CartRepositoryMwLogger) DeleteItem(ctx context.Context, db *gorm.DB, item *entity.CartItem) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.DeleteItem(ctx, db, item)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"item": item,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *CartRepositoryMwLogger) FindItemsByCartID(ctx context.Context, db *gorm.DB, itemList *entity.CartItemList, cartID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindItemsByCartID(ctx, db, itemList, cartID)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"cart_id": cartID,
		"count":   len(*itemList),
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *CartRepositoryMwLogger) FindByUserIDForUpdate(ctx context.Context, db *gorm.DB, cart *entity.Cart, userID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByUserIDForUpdate(ctx, db, cart, userID)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"user_id": userID,
		"cart":    cart,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *CartRepositoryMwLogger) ClearItemsByCartID(ctx context.Context, db *gorm.DB, itemList *entity.CartItemList) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.ClearItemsByCartID(ctx, db, itemList)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"count": len(*itemList),
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *CartRepositoryMwLogger) AttachLiveData(ctx context.Context, db *gorm.DB, itemList *entity.CartItemList) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.AttachLiveData(ctx, db, itemList)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"count": len(*itemList),
	}
	logkit.LogMw(ctx, fields, err)

	return err
}
