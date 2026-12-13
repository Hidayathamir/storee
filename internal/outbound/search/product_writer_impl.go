package search

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
)

func (s *ProductWriterImpl) IndexProduct(ctx context.Context, doc dto.ProductSearchDocument) error {
	return s.engine.IndexProduct(ctx, doc)
}

func (s *ProductWriterImpl) DeleteProduct(ctx context.Context, id int64) error {
	return s.engine.DeleteProduct(ctx, id)
}
