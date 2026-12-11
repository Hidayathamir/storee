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
