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

var _ ShipmentRepository = &ShipmentRepositoryMwLogger{}

type ShipmentRepositoryMwLogger struct {
	Next ShipmentRepository
}

func NewShipmentRepositoryMwLogger(next ShipmentRepository) *ShipmentRepositoryMwLogger {
	return &ShipmentRepositoryMwLogger{
		Next: next,
	}
}

func (r *ShipmentRepositoryMwLogger) Create(ctx context.Context, db *gorm.DB, shipment *entity.Shipment) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Create(ctx, db, shipment)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"shipment": shipment,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *ShipmentRepositoryMwLogger) FindByOrderID(ctx context.Context, db *gorm.DB, shipment *entity.Shipment, orderID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByOrderID(ctx, db, shipment, orderID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"order_id": orderID,
		"shipment": shipment,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *ShipmentRepositoryMwLogger) FindByOrderIDForUpdate(ctx context.Context, db *gorm.DB, shipment *entity.Shipment, orderID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByOrderIDForUpdate(ctx, db, shipment, orderID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"order_id": orderID,
		"shipment": shipment,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *ShipmentRepositoryMwLogger) MarkDelivered(ctx context.Context, db *gorm.DB, shipment *entity.Shipment) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.MarkDelivered(ctx, db, shipment)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"shipment": shipment,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}
