package messaging

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"github.com/Hidayathamir/storee/internal/provider"
	"github.com/twmb/franz-go/pkg/kgo"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockOutboxProducer.go -pkg=mock . OutboxProducer

type OutboxProducer interface {
	ProducePending(ctx context.Context) error
	CleanupProduced(ctx context.Context) (int64, error)
}

var _ OutboxProducer = &OutboxProducerImpl{}

type OutboxProducerImpl struct {
	Cfg              *config.Config
	DB               *gorm.DB
	Client           provider.SyncProducer
	OutboxRepository repository.OutboxRepository
}

func NewOutboxProducer(
	cfg *config.Config,
	db *gorm.DB,
	client *kgo.Client,
	outboxRepository repository.OutboxRepository,
) *OutboxProducerImpl {
	return &OutboxProducerImpl{
		Cfg:              cfg,
		DB:               db,
		Client:           client,
		OutboxRepository: outboxRepository,
	}
}
