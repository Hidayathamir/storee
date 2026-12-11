package flashsaleusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ FlashSaleUsecase = &FlashSaleUsecaseMwLogger{}

type FlashSaleUsecaseMwLogger struct {
	Next FlashSaleUsecase
}

func NewFlashSaleUsecaseMwLogger(next FlashSaleUsecase) *FlashSaleUsecaseMwLogger {
	return &FlashSaleUsecaseMwLogger{
		Next: next,
	}
}

func (u *FlashSaleUsecaseMwLogger) Create(ctx context.Context, req dto.CreateFlashSaleRequest) (dto.FlashSaleResponse, error) {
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

func (u *FlashSaleUsecaseMwLogger) Update(ctx context.Context, req dto.UpdateFlashSaleRequest) (dto.FlashSaleResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.Update(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *FlashSaleUsecaseMwLogger) Delete(ctx context.Context, req dto.DeleteFlashSaleRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.Delete(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (u *FlashSaleUsecaseMwLogger) GetByID(ctx context.Context, req dto.GetFlashSaleRequest) (dto.FlashSaleResponse, error) {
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

func (u *FlashSaleUsecaseMwLogger) List(ctx context.Context, req dto.ListFlashSalesRequest) (dto.ListFlashSalesResponse, error) {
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
