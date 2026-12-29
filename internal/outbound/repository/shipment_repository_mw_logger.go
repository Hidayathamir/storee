package repository

import (
	"context"
	"time"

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

func (r *ShipmentRepositoryMwLogger) AddEvent(ctx context.Context, db *gorm.DB, event *entity.ShipmentEvent) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.AddEvent(ctx, db, event)
	})
	telemetry.RecordError(span, err)

	logkit.LogMw(ctx, logrus.Fields{"event": event}, err)
	return err
}

func (r *ShipmentRepositoryMwLogger) FindEvents(ctx context.Context, db *gorm.DB, eventList *entity.ShipmentEventList, shipmentID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindEvents(ctx, db, eventList, shipmentID)
	})
	telemetry.RecordError(span, err)

	logkit.LogMw(ctx, logrus.Fields{"event_list": eventList, "shipment_id": shipmentID}, err)
	return err
}

func (r *ShipmentRepositoryMwLogger) FindMovingIDs(ctx context.Context, db *gorm.DB, ids *[]int64, now time.Time, limit int, excludeIDs []int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindMovingIDs(ctx, db, ids, now, limit, excludeIDs)
	})
	telemetry.RecordError(span, err)

	logkit.LogMw(ctx, logrus.Fields{"ids": ids, "exclude_ids": excludeIDs}, err)
	return err
}

func (r *ShipmentRepositoryMwLogger) FindByIDForUpdate(ctx context.Context, db *gorm.DB, shipment *entity.Shipment, id int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByIDForUpdate(ctx, db, shipment, id)
	})
	telemetry.RecordError(span, err)

	logkit.LogMw(ctx, logrus.Fields{"shipment": shipment}, err)
	return err
}

func (r *ShipmentRepositoryMwLogger) SetNextStepAt(ctx context.Context, db *gorm.DB, shipmentID int64, at *time.Time) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.SetNextStepAt(ctx, db, shipmentID, at)
	})
	telemetry.RecordError(span, err)

	logkit.LogMw(ctx, logrus.Fields{"shipment_id": shipmentID, "at": at}, err)
	return err
}
