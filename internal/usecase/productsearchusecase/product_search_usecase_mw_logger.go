package productsearchusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ ProductSearchUsecase = &ProductSearchUsecaseMwLogger{}

type ProductSearchUsecaseMwLogger struct {
	Next ProductSearchUsecase
}

func NewProductSearchUsecaseMwLogger(next ProductSearchUsecase) *ProductSearchUsecaseMwLogger {
	return &ProductSearchUsecaseMwLogger{
		Next: next,
	}
}

func (u *ProductSearchUsecaseMwLogger) Search(ctx context.Context, req dto.SearchProductsRequest) (dto.SearchProductsResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.Search(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *ProductSearchUsecaseMwLogger) SyncProduct(ctx context.Context, event dto.ProductChangedEvent) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.SyncProduct(ctx, event)
	telemetry.RecordError(span, err)

	logkit.LogMw(ctx, logrus.Fields{"product_id": event.ProductID}, err)

	return err
}

func (u *ProductSearchUsecaseMwLogger) Reindex(ctx context.Context) (dto.ReindexProductsResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.Reindex(ctx)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *ProductSearchUsecaseMwLogger) ListViewed(ctx context.Context, req dto.ListViewedProductsRequest) (dto.ProductPicksResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.ListViewed(ctx, req)
	telemetry.RecordError(span, err)

	logkit.LogMw(ctx, logrus.Fields{"req": req, "count": len(res.Items)}, err)
	return res, err
}

func (u *ProductSearchUsecaseMwLogger) Recommend(ctx context.Context, req dto.RecommendProductsRequest) (dto.ProductPicksResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.Recommend(ctx, req)
	telemetry.RecordError(span, err)

	logkit.LogMw(ctx, logrus.Fields{"req": req, "count": len(res.Items)}, err)
	return res, err
}

func (u *ProductSearchUsecaseMwLogger) RecordView(ctx context.Context, req dto.ViewProductRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.RecordView(ctx, req)
	telemetry.RecordError(span, err)

	logkit.LogMw(ctx, logrus.Fields{"req": req}, err)
	return err
}
