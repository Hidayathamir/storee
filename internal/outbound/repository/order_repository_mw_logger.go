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

var _ OrderRepository = &OrderRepositoryMwLogger{}

type OrderRepositoryMwLogger struct {
	Next OrderRepository
}

func NewOrderRepositoryMwLogger(next OrderRepository) *OrderRepositoryMwLogger {
	return &OrderRepositoryMwLogger{
		Next: next,
	}
}

func (r *OrderRepositoryMwLogger) CreateCheckout(ctx context.Context, db *gorm.DB, checkout *entity.Checkout) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.CreateCheckout(ctx, db, checkout)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"checkout": checkout,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *OrderRepositoryMwLogger) Create(ctx context.Context, db *gorm.DB, order *entity.Order) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Create(ctx, db, order)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"order": order,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *OrderRepositoryMwLogger) CreateItems(ctx context.Context, db *gorm.DB, itemList *entity.OrderItemList) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.CreateItems(ctx, db, itemList)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"count": len(*itemList),
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *OrderRepositoryMwLogger) CreateItemOptions(ctx context.Context, db *gorm.DB, optionList *entity.OrderItemOptionList) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.CreateItemOptions(ctx, db, optionList)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"count": len(*optionList),
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *OrderRepositoryMwLogger) FindPageByUserID(ctx context.Context, db *gorm.DB, orderList *entity.OrderList, userID int64, cursor pagination.Cursor, hasCursor bool, limit int) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindPageByUserID(ctx, db, orderList, userID, cursor, hasCursor, limit)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"user_id": userID,
		"count":   len(*orderList),
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *OrderRepositoryMwLogger) FindPage(ctx context.Context, db *gorm.DB, orderList *entity.OrderList, scope string, userID int64, status string, cursor pagination.Cursor, hasCursor bool, limit int) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindPage(ctx, db, orderList, scope, userID, status, cursor, hasCursor, limit)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"user_id": userID,
		"scope":   scope,
		"status":  status,
		"count":   len(*orderList),
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *OrderRepositoryMwLogger) FindByIDForUpdate(ctx context.Context, db *gorm.DB, order *entity.Order, id int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByIDForUpdate(ctx, db, order, id)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"id":    id,
		"order": order,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *OrderRepositoryMwLogger) FindByCheckoutIDForUpdate(ctx context.Context, db *gorm.DB, orderList *entity.OrderList, checkoutID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByCheckoutIDForUpdate(ctx, db, orderList, checkoutID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"checkout_id": checkoutID,
		"count":       len(*orderList),
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *OrderRepositoryMwLogger) UpdateStatus(ctx context.Context, db *gorm.DB, order *entity.Order, status string) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.UpdateStatus(ctx, db, order, status)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"order":  order,
		"status": status,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *OrderRepositoryMwLogger) FindByID(ctx context.Context, db *gorm.DB, order *entity.Order, id int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByID(ctx, db, order, id)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"id":    id,
		"order": order,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *OrderRepositoryMwLogger) FindItemsByOrderID(ctx context.Context, db *gorm.DB, itemList *entity.OrderItemList, orderID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindItemsByOrderID(ctx, db, itemList, orderID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"order_id": orderID,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *OrderRepositoryMwLogger) FindDueIDs(ctx context.Context, db *gorm.DB, ids *[]int64, status string, due time.Time, limit int, excludeIDs []int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindDueIDs(ctx, db, ids, status, due, limit, excludeIDs)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"status":     status,
		"due":        due,
		"limit":      limit,
		"excludeIDs": excludeIDs,
		"ids":        ids,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *OrderRepositoryMwLogger) CreateRefund(ctx context.Context, db *gorm.DB, refund *entity.Refund) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.CreateRefund(ctx, db, refund)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"refund": refund,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *OrderRepositoryMwLogger) CreateReturn(ctx context.Context, db *gorm.DB, ret *entity.OrderReturn) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.CreateReturn(ctx, db, ret)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"order_id": ret.OrderID,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *OrderRepositoryMwLogger) FindReturnByOrderID(ctx context.Context, db *gorm.DB, ret *entity.OrderReturn, orderID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindReturnByOrderID(ctx, db, ret, orderID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"order_id": orderID,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *OrderRepositoryMwLogger) UpdateReturn(ctx context.Context, db *gorm.DB, ret *entity.OrderReturn) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.UpdateReturn(ctx, db, ret)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"order_id": ret.OrderID,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *OrderRepositoryMwLogger) SumSellerAmount(ctx context.Context, db *gorm.DB, sellerID int64, statuses []string) (int64, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	sum, err := retrykit.DBRetryWithData(ctx, func() (int64, error) {
		return r.Next.SumSellerAmount(ctx, db, sellerID, statuses)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"seller_id": sellerID,
		"statuses":  statuses,
	}
	logkit.LogMw(ctx, fields, err)
	return sum, err
}

func (r *OrderRepositoryMwLogger) FindIDsOfBannedSellers(ctx context.Context, db *gorm.DB, ids *[]int64, status string, limit int, excludeIDs []int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindIDsOfBannedSellers(ctx, db, ids, status, limit, excludeIDs)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"status": status,
		"count":  len(*ids),
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *OrderRepositoryMwLogger) FindSellerDays(ctx context.Context, db *gorm.DB, days *[]entity.SellerDay, sellerID int64, since time.Time) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindSellerDays(ctx, db, days, sellerID, since)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"seller_id": sellerID,
		"since":     since,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *OrderRepositoryMwLogger) FindSellerBestProducts(ctx context.Context, db *gorm.DB, products *[]entity.SellerBestProduct, sellerID int64, since time.Time, limit int) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindSellerBestProducts(ctx, db, products, sellerID, since, limit)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"seller_id": sellerID,
		"since":     since,
		"limit":     limit,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *OrderRepositoryMwLogger) FindSellerToDo(ctx context.Context, db *gorm.DB, toDo *entity.SellerToDo, sellerID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindSellerToDo(ctx, db, toDo, sellerID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"seller_id": sellerID,
		"to_do":     toDo,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}
