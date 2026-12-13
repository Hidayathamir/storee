package search

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
)

func (s *ProductSearcherImpl) SearchProducts(ctx context.Context, req dto.SearchProductsRequest) ([]int64, int64, error) {
	return s.engine.SearchProducts(ctx, req)
}

func (s *ProductSearcherImpl) IndexProduct(ctx context.Context, doc dto.ProductSearchDocument) error {
	return s.engine.IndexProduct(ctx, doc)
}
