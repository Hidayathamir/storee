package messaging

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockProducerProductChanged.go -pkg=mock . ProductChangedProducer

type ProductChangedProducer interface {
	SendProductChanged(ctx context.Context, db *gorm.DB, event *dto.ProductChangedEvent) error
}

var _ ProductChangedProducer = &ProductChangedProducerImpl{}

type ProductChangedProducerImpl struct {
	Cfg              *config.Config
	OutboxRepository repository.OutboxRepository
}

func NewProductChangedProducer(cfg *config.Config, outboxRepository repository.OutboxRepository) *ProductChangedProducerImpl {
	return &ProductChangedProducerImpl{
		Cfg:              cfg,
		OutboxRepository: outboxRepository,
	}
}
