package search

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
)

func (s *VariantProductWriterImpl) IndexProduct(ctx context.Context, doc dto.ProductSearchDocument) error {
	return s.engine.IndexProduct(ctx, doc)
}
