package search

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/retrykit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ VariantProductWriter = &VariantProductWriterMwLogger{}

type VariantProductWriterMwLogger struct {
	Next VariantProductWriter
}

func NewVariantProductWriterMwLogger(next VariantProductWriter) *VariantProductWriterMwLogger {
	return &VariantProductWriterMwLogger{
		Next: next,
	}
}

func (s *VariantProductWriterMwLogger) IndexProduct(ctx context.Context, doc dto.ProductSearchDocument) error {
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
