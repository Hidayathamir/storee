package search

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/esapi"
)

//go:generate moq -out=../../mock/MockProductIndexer.go -pkg=mock . ProductIndexer

type ProductIndexer interface {
	IndexProduct(ctx context.Context, doc dto.ProductSearchDocument) error
	DeleteProduct(ctx context.Context, id int64) error
	SearchProducts(ctx context.Context, req dto.SearchProductsRequest) ([]int64, int64, error)
}

var _ ProductIndexer = &ProductIndexerImpl{}

type ProductIndexerImpl struct {
	Cfg *config.Config
	ES  *esapi.API
}

func NewProductIndexer(cfg *config.Config, client *elasticsearch.Client) *ProductIndexerImpl {
	return &ProductIndexerImpl{
		Cfg: cfg,
		ES:  client.API,
	}
}
