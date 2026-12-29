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

var _ PaymentRepository = &PaymentRepositoryMwLogger{}

type PaymentRepositoryMwLogger struct {
	Next PaymentRepository
}

func NewPaymentRepositoryMwLogger(next PaymentRepository) *PaymentRepositoryMwLogger {
	return &PaymentRepositoryMwLogger{
		Next: next,
	}
}

func (r *PaymentRepositoryMwLogger) Create(ctx context.Context, db *gorm.DB, payment *entity.Payment) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Create(ctx, db, payment)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"payment": payment,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *PaymentRepositoryMwLogger) FindByIDForUpdate(ctx context.Context, db *gorm.DB, payment *entity.Payment, id int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByIDForUpdate(ctx, db, payment, id)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"id":      id,
		"payment": payment,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *PaymentRepositoryMwLogger) FindPendingByCheckoutID(ctx context.Context, db *gorm.DB, payment *entity.Payment, checkoutID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindPendingByCheckoutID(ctx, db, payment, checkoutID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"checkout_id": checkoutID,
		"payment":     payment,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *PaymentRepositoryMwLogger) MarkPaid(ctx context.Context, db *gorm.DB, payment *entity.Payment) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.MarkPaid(ctx, db, payment)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"payment": payment,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *PaymentRepositoryMwLogger) MarkRefunded(ctx context.Context, db *gorm.DB, payment *entity.Payment) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.MarkRefunded(ctx, db, payment)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"payment": payment,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}
