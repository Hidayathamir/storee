package search

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/retrykit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ ProductWriter = &ProductWriterMwLogger{}

type ProductWriterMwLogger struct {
	Next ProductWriter
}

func NewProductWriterMwLogger(next ProductWriter) *ProductWriterMwLogger {
	return &ProductWriterMwLogger{
		Next: next,
	}
}

func (s *ProductWriterMwLogger) IndexProduct(ctx context.Context, doc dto.ProductSearchDocument) error {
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

func (s *ProductWriterMwLogger) DeleteProduct(ctx context.Context, id int64) error {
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
