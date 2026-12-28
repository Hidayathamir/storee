package search

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/elastic/go-elasticsearch/v8"
)

//go:generate moq -out=../../mock/MockSearchProductSearcher.go -pkg=mock . ProductSearcher

type ProductSearcher interface {
	SearchProducts(ctx context.Context, req dto.SearchProductsRequest) (dto.SearchProductsResult, error)
	IndexProduct(ctx context.Context, doc dto.ProductSearchDocument) error
	DeleteProduct(ctx context.Context, id int64, version int64) error
}

var _ ProductSearcher = &ProductSearcherImpl{}

type ProductSearcherImpl struct {
	engine *productEngine
}

func NewProductSearcher(cfg *config.Config, client *elasticsearch.Client) *ProductSearcherImpl {
	return &ProductSearcherImpl{
		engine: &productEngine{
			Cfg: cfg,
			ES:  client.API,
		},
	}
}
