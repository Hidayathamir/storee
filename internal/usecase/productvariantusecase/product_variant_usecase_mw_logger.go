package productvariantusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ ProductVariantUsecase = &ProductVariantUsecaseMwLogger{}

type ProductVariantUsecaseMwLogger struct {
	Next ProductVariantUsecase
}

func NewProductVariantUsecaseMwLogger(next ProductVariantUsecase) *ProductVariantUsecaseMwLogger {
	return &ProductVariantUsecaseMwLogger{
		Next: next,
	}
}

func (u *ProductVariantUsecaseMwLogger) Create(ctx context.Context, req dto.CreateProductVariantRequest) (dto.ProductVariantResponse, error) {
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

func (u *ProductVariantUsecaseMwLogger) Update(ctx context.Context, req dto.UpdateProductVariantRequest) (dto.ProductVariantResponse, error) {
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

func (u *ProductVariantUsecaseMwLogger) Delete(ctx context.Context, req dto.DeleteProductVariantRequest) error {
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

func (u *ProductVariantUsecaseMwLogger) ListByProduct(ctx context.Context, req dto.ListProductVariantsRequest) (dto.ListProductVariantsResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.ListByProduct(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *ProductVariantUsecaseMwLogger) DecrementStock(ctx context.Context, req dto.DecrementVariantStockRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.DecrementStock(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}
