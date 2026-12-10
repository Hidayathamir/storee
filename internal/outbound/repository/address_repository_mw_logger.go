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

var _ AddressRepository = &AddressRepositoryMwLogger{}

type AddressRepositoryMwLogger struct {
	Next AddressRepository
}

func NewAddressRepositoryMwLogger(next AddressRepository) *AddressRepositoryMwLogger {
	return &AddressRepositoryMwLogger{
		Next: next,
	}
}

func (r *AddressRepositoryMwLogger) Create(ctx context.Context, db *gorm.DB, address *entity.Address) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Create(ctx, db, address)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"address": address,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *AddressRepositoryMwLogger) Update(ctx context.Context, db *gorm.DB, address *entity.Address) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Update(ctx, db, address)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"address": address,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *AddressRepositoryMwLogger) Delete(ctx context.Context, db *gorm.DB, address *entity.Address) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Delete(ctx, db, address)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"address": address,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *AddressRepositoryMwLogger) FindByID(ctx context.Context, db *gorm.DB, address *entity.Address, id int64, userID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByID(ctx, db, address, id, userID)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"id":      id,
		"user_id": userID,
		"address": address,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *AddressRepositoryMwLogger) FindByUserID(ctx context.Context, db *gorm.DB, addressList *entity.AddressList, userID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByUserID(ctx, db, addressList, userID)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"user_id":     userID,
		"addressList": addressList,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *AddressRepositoryMwLogger) ClearDefault(ctx context.Context, db *gorm.DB, userID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.ClearDefault(ctx, db, userID)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"user_id": userID,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}
