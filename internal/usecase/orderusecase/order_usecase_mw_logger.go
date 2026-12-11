package orderusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ OrderUsecase = &OrderUsecaseMwLogger{}

type OrderUsecaseMwLogger struct {
	Next OrderUsecase
}

func NewOrderUsecaseMwLogger(next OrderUsecase) *OrderUsecaseMwLogger {
	return &OrderUsecaseMwLogger{
		Next: next,
	}
}

func (u *OrderUsecaseMwLogger) Create(ctx context.Context, req dto.CreateOrderRequest) (dto.OrderResponse, error) {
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

func (u *OrderUsecaseMwLogger) GetByID(ctx context.Context, req dto.GetOrderRequest) (dto.OrderResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.GetByID(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *OrderUsecaseMwLogger) List(ctx context.Context, req dto.ListOrdersRequest) (dto.ListOrdersResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.List(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}
