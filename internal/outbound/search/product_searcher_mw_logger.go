package search

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/retrykit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ ProductSearcher = &ProductSearcherMwLogger{}

type ProductSearcherMwLogger struct {
	Next ProductSearcher
}

func NewProductSearcherMwLogger(next ProductSearcher) *ProductSearcherMwLogger {
	return &ProductSearcherMwLogger{
		Next: next,
	}
}

func (s *ProductSearcherMwLogger) SearchProducts(ctx context.Context, req dto.SearchProductsRequest) (dto.SearchProductsResult, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	result, err := retrykit.SearchRetryWithData(ctx, func() (dto.SearchProductsResult, error) {
		return s.Next.SearchProducts(ctx, req)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"q":           req.Query,
		"category_id": req.CategoryID,
		"seller_id":   req.SellerID,
		"min_price":   req.MinPrice,
		"max_price":   req.MaxPrice,
		"min_rating":  req.MinRating,
		"in_stock":    req.InStock,
		"sort":        req.Sort,
		"limit":       req.Limit,
		"offset":      req.Offset,
		"count":       len(result.IDs),
		"total":       result.Total,
	}
	logkit.LogMw(ctx, fields, err)

	return result, err
}

func (s *ProductSearcherMwLogger) DeleteProduct(ctx context.Context, id int64, version int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.SearchRetry(ctx, func() error {
		return s.Next.DeleteProduct(ctx, id, version)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"product_id": id,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (s *ProductSearcherMwLogger) IndexProduct(ctx context.Context, doc dto.ProductSearchDocument) error {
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
