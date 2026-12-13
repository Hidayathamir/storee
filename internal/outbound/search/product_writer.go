package search

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/elastic/go-elasticsearch/v8"
)

//go:generate moq -out=../../mock/MockSearchProductWriter.go -pkg=mock . ProductWriter

type ProductWriter interface {
	IndexProduct(ctx context.Context, doc dto.ProductSearchDocument) error
	DeleteProduct(ctx context.Context, id int64) error
}

var _ ProductWriter = &ProductWriterImpl{}

type ProductWriterImpl struct {
	engine *productEngine
}

func NewProductWriter(cfg *config.Config, client *elasticsearch.Client) *ProductWriterImpl {
	return &ProductWriterImpl{
		engine: &productEngine{
			Cfg: cfg,
			ES:  client.API,
		},
	}
}
