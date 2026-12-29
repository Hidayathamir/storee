package shipmentusecase

import (
	"context"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ ShipmentUsecase = &ShipmentUsecaseMwLogger{}

type ShipmentUsecaseMwLogger struct {
	Next ShipmentUsecase
}

func NewShipmentUsecaseMwLogger(next ShipmentUsecase) *ShipmentUsecaseMwLogger {
	return &ShipmentUsecaseMwLogger{
		Next: next,
	}
}

func (u *ShipmentUsecaseMwLogger) Create(ctx context.Context, req dto.CreateShipmentRequest) (dto.ShipmentResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.Create(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}

func (u *ShipmentUsecaseMwLogger) Complete(ctx context.Context, req dto.CompleteShipmentRequest) (dto.ShipmentResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.Complete(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}

func (u *ShipmentUsecaseMwLogger) GetByOrderID(ctx context.Context, req dto.GetShipmentRequest) (dto.ShipmentResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.GetByOrderID(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}

func (u *ShipmentUsecaseMwLogger) RequestReturn(ctx context.Context, req dto.RequestReturnRequest) (dto.ReturnResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.RequestReturn(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}

func (u *ShipmentUsecaseMwLogger) DisputeReturn(ctx context.Context, req dto.DisputeReturnRequest) (dto.ReturnResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.DisputeReturn(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}

func (u *ShipmentUsecaseMwLogger) ApproveReturn(ctx context.Context, req dto.DecideReturnRequest) (dto.ReturnResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.ApproveReturn(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}

func (u *ShipmentUsecaseMwLogger) RejectReturn(ctx context.Context, req dto.DecideReturnRequest) (dto.ReturnResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.RejectReturn(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}

func (u *ShipmentUsecaseMwLogger) CompleteDue(ctx context.Context, now time.Time, limit int, excludeIDs []int64) (int, int, []int64, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	scanned, done, failedIDs, err := u.Next.CompleteDue(ctx, now, limit, excludeIDs)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"now":        now,
		"limit":      limit,
		"excludeIDs": excludeIDs,
		"scanned":    scanned,
		"done":       done,
		"failedIDs":  failedIDs,
	}
	logkit.LogMw(ctx, fields, err)
	return scanned, done, failedIDs, err
}

func (u *ShipmentUsecaseMwLogger) RefundDue(ctx context.Context, now time.Time, limit int, excludeIDs []int64) (int, int, []int64, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	scanned, done, failedIDs, err := u.Next.RefundDue(ctx, now, limit, excludeIDs)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"now":        now,
		"limit":      limit,
		"excludeIDs": excludeIDs,
		"scanned":    scanned,
		"done":       done,
		"failedIDs":  failedIDs,
	}
	logkit.LogMw(ctx, fields, err)
	return scanned, done, failedIDs, err
}

func (u *ShipmentUsecaseMwLogger) DisputeOfBannedSellers(ctx context.Context, now time.Time, limit int, excludeIDs []int64) (int, int, []int64, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	scanned, done, failedIDs, err := u.Next.DisputeOfBannedSellers(ctx, now, limit, excludeIDs)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"now":        now,
		"limit":      limit,
		"excludeIDs": excludeIDs,
		"scanned":    scanned,
		"done":       done,
		"failedIDs":  failedIDs,
	}
	logkit.LogMw(ctx, fields, err)
	return scanned, done, failedIDs, err
}

func (u *ShipmentUsecaseMwLogger) MoveParcels(ctx context.Context, now time.Time, limit int, excludeIDs []int64) (int, int, []int64, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	scanned, done, failedIDs, err := u.Next.MoveParcels(ctx, now, limit, excludeIDs)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"now":        now,
		"limit":      limit,
		"excludeIDs": excludeIDs,
		"scanned":    scanned,
		"done":       done,
		"failedIDs":  failedIDs,
	}
	logkit.LogMw(ctx, fields, err)
	return scanned, done, failedIDs, err
}
