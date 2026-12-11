package search

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/retrykit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ ProductIndexer = &ProductIndexerMwLogger{}

type ProductIndexerMwLogger struct {
	Next ProductIndexer
}

func NewProductIndexerMwLogger(next ProductIndexer) *ProductIndexerMwLogger {
	return &ProductIndexerMwLogger{
		Next: next,
	}
}

func (s *ProductIndexerMwLogger) IndexProduct(ctx context.Context, doc dto.ProductSearchDocument) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.SearchRetry(ctx, func() error {
		return s.Next.IndexProduct(ctx, doc)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"product_id": doc.ID,
		"name":       doc.Name,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (s *ProductIndexerMwLogger) DeleteProduct(ctx context.Context, id int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.SearchRetry(ctx, func() error {
		return s.Next.DeleteProduct(ctx, id)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"product_id": id,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (s *ProductIndexerMwLogger) SearchProducts(ctx context.Context, req dto.SearchProductsRequest) ([]int64, int64, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	type searchResult struct {
		IDs   []int64
		Total int64
	}
	result, err := retrykit.SearchRetryWithData(ctx, func() (searchResult, error) {
		ids, total, err := s.Next.SearchProducts(ctx, req)
		return searchResult{IDs: ids, Total: total}, err
	})
	ids := result.IDs
	total := result.Total
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"q":           req.Query,
		"category_id": req.CategoryID,
		"limit":       req.Limit,
		"offset":      req.Offset,
		"count":       len(ids),
		"total":       total,
	}
	logkit.LogMw(ctx, fields, err)

	return ids, total, err
}
