package shipmentusecase

import (
	"context"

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
