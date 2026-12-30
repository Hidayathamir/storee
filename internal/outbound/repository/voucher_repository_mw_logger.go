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

var _ VoucherRepository = &VoucherRepositoryMwLogger{}

type VoucherRepositoryMwLogger struct {
	Next VoucherRepository
}

func NewVoucherRepositoryMwLogger(next VoucherRepository) *VoucherRepositoryMwLogger {
	return &VoucherRepositoryMwLogger{
		Next: next,
	}
}

func (r *VoucherRepositoryMwLogger) Create(ctx context.Context, db *gorm.DB, voucher *entity.Voucher) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Create(ctx, db, voucher)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"voucher": voucher,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *VoucherRepositoryMwLogger) Update(ctx context.Context, db *gorm.DB, voucher *entity.Voucher) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Update(ctx, db, voucher)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"voucher": voucher,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *VoucherRepositoryMwLogger) Delete(ctx context.Context, db *gorm.DB, voucher *entity.Voucher) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Delete(ctx, db, voucher)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"voucher": voucher,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *VoucherRepositoryMwLogger) FindByID(ctx context.Context, db *gorm.DB, voucher *entity.Voucher, id int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByID(ctx, db, voucher, id)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"id":      id,
		"voucher": voucher,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *VoucherRepositoryMwLogger) FindByIDForUpdate(ctx context.Context, db *gorm.DB, voucher *entity.Voucher, id int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByIDForUpdate(ctx, db, voucher, id)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"id":      id,
		"voucher": voucher,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *VoucherRepositoryMwLogger) FindByCodeForUpdate(ctx context.Context, db *gorm.DB, voucher *entity.Voucher, code string) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByCodeForUpdate(ctx, db, voucher, code)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"code":    code,
		"voucher": voucher,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *VoucherRepositoryMwLogger) FindPage(ctx context.Context, db *gorm.DB, voucherList *entity.VoucherList, sellerID *int64, cursor pagination.Cursor, hasCursor bool, limit int) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindPage(ctx, db, voucherList, sellerID, cursor, hasCursor, limit)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"count": len(*voucherList),
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *VoucherRepositoryMwLogger) Redeem(ctx context.Context, db *gorm.DB, voucher *entity.Voucher, now time.Time) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Redeem(ctx, db, voucher, now)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"voucher": voucher,
		"now":     now,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *VoucherRepositoryMwLogger) FindByCode(ctx context.Context, db *gorm.DB, voucher *entity.Voucher, code string) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByCode(ctx, db, voucher, code)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"code":    code,
		"voucher": voucher,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *VoucherRepositoryMwLogger) Release(ctx context.Context, db *gorm.DB, voucherID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Release(ctx, db, voucherID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"voucher_id": voucherID,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *VoucherRepositoryMwLogger) FindUsable(ctx context.Context, db *gorm.DB, voucherList *entity.VoucherList, sellerIDs []int64, userID int64, now time.Time, limit int) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindUsable(ctx, db, voucherList, sellerIDs, userID, now, limit)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"count":      len(*voucherList),
		"seller_ids": sellerIDs,
		"user_id":    userID,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *VoucherRepositoryMwLogger) FindRunning(ctx context.Context, db *gorm.DB, voucherList *entity.VoucherList, sellerID int64, now time.Time, limit int) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindRunning(ctx, db, voucherList, sellerID, now, limit)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"count":     len(*voucherList),
		"seller_id": sellerID,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *VoucherRepositoryMwLogger) CountUserRedemptions(ctx context.Context, db *gorm.DB, count *int64, voucherID int64, userID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.CountUserRedemptions(ctx, db, count, voucherID, userID)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"count":      *count,
		"voucher_id": voucherID,
		"user_id":    userID,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}
