package productreportusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ ProductReportUsecase = &ProductReportUsecaseMwLogger{}

type ProductReportUsecaseMwLogger struct {
	Next ProductReportUsecase
}

func NewProductReportUsecaseMwLogger(next ProductReportUsecase) *ProductReportUsecaseMwLogger {
	return &ProductReportUsecaseMwLogger{
		Next: next,
	}
}

func (u *ProductReportUsecaseMwLogger) List(ctx context.Context, req dto.ListProductReportsRequest) (dto.ListProductReportsResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.List(ctx, req)
	telemetry.RecordError(span, err)

	logkit.LogMw(ctx, logrus.Fields{"req": req, "count": len(res.Items)}, err)
	return res, err
}

func (u *ProductReportUsecaseMwLogger) Create(ctx context.Context, req dto.CreateProductReportRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.Create(ctx, req)
	telemetry.RecordError(span, err)

	logkit.LogMw(ctx, logrus.Fields{"req": req}, err)
	return err
}

func (u *ProductReportUsecaseMwLogger) Resolve(ctx context.Context, req dto.ResolveProductReportRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.Resolve(ctx, req)
	telemetry.RecordError(span, err)

	logkit.LogMw(ctx, logrus.Fields{"req": req}, err)
	return err
}

func (u *ProductReportUsecaseMwLogger) RemoveProduct(ctx context.Context, req dto.RemoveProductRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.RemoveProduct(ctx, req)
	telemetry.RecordError(span, err)

	logkit.LogMw(ctx, logrus.Fields{"req": req}, err)
	return err
}

func (u *ProductReportUsecaseMwLogger) RestoreProduct(ctx context.Context, req dto.RestoreProductRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.RestoreProduct(ctx, req)
	telemetry.RecordError(span, err)

	logkit.LogMw(ctx, logrus.Fields{"req": req}, err)
	return err
}
