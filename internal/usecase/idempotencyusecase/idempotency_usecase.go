package idempotencyusecase

import (
	"context"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockUsecaseIdempotency.go -pkg=mock . IdempotencyUsecase

// Meta carries one record's de-dup identity into RunDedupeTx.
type Meta struct {
	Key           string
	ConsumerGroup string
	Topic         string
	Partition     int32
	Offset        int64
}

type IdempotencyUsecase interface {
	InsertIfNotExists(ctx context.Context, key, consumerGroup, topic string, partition int32, offset int64) (bool, error)
	DeleteOlderThan(ctx context.Context, age time.Duration) (int64, error)
	RunDedupeTx(ctx context.Context, m Meta, fn func(ctx context.Context) error) (duplicate bool, err error)
}

var _ IdempotencyUsecase = &IdempotencyUsecaseImpl{}

type IdempotencyUsecaseImpl struct {
	Config                *config.Config
	DB                    *gorm.DB
	IdempotencyRepository repository.IdempotencyRepository
}

func NewIdempotencyUsecase(
	cfg *config.Config,
	db *gorm.DB,
	idempotencyRepository repository.IdempotencyRepository,
) *IdempotencyUsecaseImpl {
	return &IdempotencyUsecaseImpl{
		Config:                cfg,
		DB:                    db,
		IdempotencyRepository: idempotencyRepository,
	}
}
