package messaging

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockProducerOrderStatus.go -pkg=mock . OrderStatusProducer

type OrderStatusProducer interface {
	SendOrderStatus(ctx context.Context, db *gorm.DB, event *dto.OrderStatusEvent) error
}

var _ OrderStatusProducer = &OrderStatusProducerImpl{}

type OrderStatusProducerImpl struct {
	Cfg              *config.Config
	OutboxRepository repository.OutboxRepository
}

func NewOrderStatusProducer(cfg *config.Config, outboxRepository repository.OutboxRepository) *OrderStatusProducerImpl {
	return &OrderStatusProducerImpl{
		Cfg:              cfg,
		OutboxRepository: outboxRepository,
	}
}
