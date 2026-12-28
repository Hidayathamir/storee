package search

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
)

func (s *ProductSearcherImpl) SearchProducts(ctx context.Context, req dto.SearchProductsRequest) (dto.SearchProductsResult, error) {
	return s.engine.SearchProducts(ctx, req)
}

func (s *ProductSearcherImpl) IndexProduct(ctx context.Context, doc dto.ProductSearchDocument) error {
	return s.engine.IndexProduct(ctx, doc)
}

func (s *ProductSearcherImpl) DeleteProduct(ctx context.Context, id int64, version int64) error {
	return s.engine.DeleteProduct(ctx, id, version)
}
