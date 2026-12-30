package cartusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ CartUsecase = &CartUsecaseMwLogger{}

type CartUsecaseMwLogger struct {
	Next CartUsecase
}

func NewCartUsecaseMwLogger(next CartUsecase) *CartUsecaseMwLogger {
	return &CartUsecaseMwLogger{
		Next: next,
	}
}

func (u *CartUsecaseMwLogger) AddItem(ctx context.Context, req dto.AddCartItemRequest) (dto.CartItemResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.AddItem(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *CartUsecaseMwLogger) UpdateItem(ctx context.Context, req dto.UpdateCartItemRequest) (dto.CartItemResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.UpdateItem(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *CartUsecaseMwLogger) DeleteItem(ctx context.Context, req dto.DeleteCartItemRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.DeleteItem(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (u *CartUsecaseMwLogger) GetCart(ctx context.Context, req dto.GetCartRequest) (dto.CartResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.GetCart(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *CartUsecaseMwLogger) Preview(ctx context.Context, req dto.CartPreviewRequest) (dto.CartPreviewResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.Preview(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *CartUsecaseMwLogger) ListVouchers(ctx context.Context, req dto.ListCartVouchersRequest) (dto.ListCartVouchersResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.ListVouchers(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}
