package search

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/elastic/go-elasticsearch/v8"
)

//go:generate moq -out=../../mock/MockSearchVariantProductWriter.go -pkg=mock . VariantProductWriter

// VariantProductWriter is the variant domain's search port. The reason it is separate from ProductWriter is because each outbound interface belongs to one domain's usecase, while both implementations forward to the same product engine.
type VariantProductWriter interface {
	IndexProduct(ctx context.Context, doc dto.ProductSearchDocument) error
}

var _ VariantProductWriter = &VariantProductWriterImpl{}

type VariantProductWriterImpl struct {
	engine *productEngine
}

func NewVariantProductWriter(cfg *config.Config, client *elasticsearch.Client) *VariantProductWriterImpl {
	return &VariantProductWriterImpl{
		engine: &productEngine{
			Cfg: cfg,
			ES:  client.API,
		},
	}
}
