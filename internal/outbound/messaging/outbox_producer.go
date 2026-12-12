package messaging

import (
	"context"
)

//go:generate moq -out=../../mock/MockOutboxProducer.go -pkg=mock . OutboxProducer

type OutboxProducer interface {
	ProducePending(ctx context.Context) error
}
