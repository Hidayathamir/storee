package messaging

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockProducerOrderStatus.go -pkg=mock . OrderStatusProducer

type OrderStatusProducer interface {
	SendOrderStatus(ctx context.Context, db *gorm.DB, event *dto.OrderStatusEvent) error
}
