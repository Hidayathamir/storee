package repository

import (
	"context"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryOutbox.go -pkg=mock . OutboxRepository

type OutboxRepository interface {
	Insert(ctx context.Context, db *gorm.DB, outbox *entity.Outbox) error
	FindPending(ctx context.Context, db *gorm.DB, outboxes *entity.OutboxList, limit int) error
	MarkProduced(ctx context.Context, db *gorm.DB, ids []int64) error
	RecordFailure(ctx context.Context, db *gorm.DB, id int64, status string, attempts int, nextAttemptAt *time.Time, lastError string) error
	DeleteProducedOlderThan(ctx context.Context, db *gorm.DB, cutoff time.Time, limit int) (int64, error)
}

var _ OutboxRepository = &OutboxRepositoryImpl{}

type OutboxRepositoryImpl struct {
	Cfg *config.Config
}

func NewOutboxRepository(cfg *config.Config) *OutboxRepositoryImpl {
	return &OutboxRepositoryImpl{
		Cfg: cfg,
	}
}
