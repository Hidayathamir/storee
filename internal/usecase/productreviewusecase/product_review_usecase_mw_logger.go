package productreviewusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ ProductReviewUsecase = &ProductReviewUsecaseMwLogger{}

type ProductReviewUsecaseMwLogger struct {
	Next ProductReviewUsecase
}

func NewProductReviewUsecaseMwLogger(next ProductReviewUsecase) *ProductReviewUsecaseMwLogger {
	return &ProductReviewUsecaseMwLogger{
		Next: next,
	}
}

func (u *ProductReviewUsecaseMwLogger) Create(ctx context.Context, req dto.CreateProductReviewRequest) (dto.ProductReviewResponse, error) {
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

func (u *ProductReviewUsecaseMwLogger) Update(ctx context.Context, req dto.UpdateProductReviewRequest) (dto.ProductReviewResponse, error) {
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

func (u *ProductReviewUsecaseMwLogger) Delete(ctx context.Context, req dto.DeleteProductReviewRequest) error {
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

func (u *ProductReviewUsecaseMwLogger) ListByProduct(ctx context.Context, req dto.ListProductReviewsRequest) (dto.ListProductReviewsResponse, error) {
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

func (u *ProductReviewUsecaseMwLogger) GetSummary(ctx context.Context, req dto.GetProductReviewSummaryRequest) (dto.ProductReviewSummaryResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.GetSummary(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}
