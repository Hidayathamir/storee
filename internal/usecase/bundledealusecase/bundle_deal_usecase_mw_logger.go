package bundledealusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ BundleDealUsecase = &BundleDealUsecaseMwLogger{}

type BundleDealUsecaseMwLogger struct {
	Next BundleDealUsecase
}

func NewBundleDealUsecaseMwLogger(next BundleDealUsecase) *BundleDealUsecaseMwLogger {
	return &BundleDealUsecaseMwLogger{
		Next: next,
	}
}

func (u *BundleDealUsecaseMwLogger) Create(ctx context.Context, req dto.CreateBundleDealRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.Create(ctx, req)
	telemetry.RecordError(span, err)

	logkit.LogMw(ctx, logrus.Fields{"req": req}, err)
	return err
}

func (u *BundleDealUsecaseMwLogger) Update(ctx context.Context, req dto.UpdateBundleDealRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.Update(ctx, req)
	telemetry.RecordError(span, err)

	logkit.LogMw(ctx, logrus.Fields{"req": req}, err)
	return err
}

func (u *BundleDealUsecaseMwLogger) Delete(ctx context.Context, req dto.DeleteBundleDealRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.Delete(ctx, req)
	telemetry.RecordError(span, err)

	logkit.LogMw(ctx, logrus.Fields{"req": req}, err)
	return err
}

func (u *BundleDealUsecaseMwLogger) ListOwn(ctx context.Context, req dto.ListBundleDealsRequest) (dto.ListBundleDealsResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.ListOwn(ctx, req)
	telemetry.RecordError(span, err)

	logkit.LogMw(ctx, logrus.Fields{"req": req, "count": len(res.Items)}, err)
	return res, err
}

func (u *BundleDealUsecaseMwLogger) ListOfProduct(ctx context.Context, req dto.ListProductBundleDealsRequest) (dto.ListBundleDealsResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.ListOfProduct(ctx, req)
	telemetry.RecordError(span, err)

	logkit.LogMw(ctx, logrus.Fields{"req": req, "count": len(res.Items)}, err)
	return res, err
}
