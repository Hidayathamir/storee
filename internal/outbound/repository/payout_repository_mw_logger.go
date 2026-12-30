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

var _ PayoutRepository = &PayoutRepositoryMwLogger{}

// PayoutRepositoryMwLogger logs no bank account.
type PayoutRepositoryMwLogger struct {
	Next PayoutRepository
}

func NewPayoutRepositoryMwLogger(next PayoutRepository) *PayoutRepositoryMwLogger {
	return &PayoutRepositoryMwLogger{Next: next}
}

func (r *PayoutRepositoryMwLogger) Create(ctx context.Context, db *gorm.DB, payout *entity.Payout) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Create(ctx, db, payout)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"id":        payout.ID,
		"seller_id": payout.SellerID,
		"amount":    payout.Amount,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *PayoutRepositoryMwLogger) FindByRequestID(ctx context.Context, db *gorm.DB, payoutList *entity.PayoutList, sellerID int64, requestID string) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByRequestID(ctx, db, payoutList, sellerID, requestID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"seller_id":  sellerID,
		"request_id": requestID,
		"found":      len(*payoutList),
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *PayoutRepositoryMwLogger) FindByIDAndSellerID(ctx context.Context, db *gorm.DB, payout *entity.Payout, id int64, sellerID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByIDAndSellerID(ctx, db, payout, id, sellerID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"id":        id,
		"seller_id": sellerID,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *PayoutRepositoryMwLogger) FindPageBySellerID(ctx context.Context, db *gorm.DB, payoutList *entity.PayoutList, sellerID int64, cursor pagination.Cursor, hasCursor bool, limit int) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindPageBySellerID(ctx, db, payoutList, sellerID, cursor, hasCursor, limit)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"seller_id": sellerID,
		"found":     len(*payoutList),
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *PayoutRepositoryMwLogger) SumBySellerID(ctx context.Context, db *gorm.DB, sellerID int64) (int64, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := retrykit.DBRetryWithData(ctx, func() (int64, error) {
		return r.Next.SumBySellerID(ctx, db, sellerID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"seller_id": sellerID,
		"sum":       res,
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}
