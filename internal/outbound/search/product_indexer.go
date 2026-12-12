package search

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
)

//go:generate moq -out=../../mock/MockProductIndexer.go -pkg=mock . ProductIndexer

type ProductIndexer interface {
	IndexProduct(ctx context.Context, doc dto.ProductSearchDocument) error
	DeleteProduct(ctx context.Context, id int64) error
	SearchProducts(ctx context.Context, req dto.SearchProductsRequest) ([]int64, int64, error)
}
