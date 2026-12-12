package repository

import (
	"context"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryIdempotency.go -pkg=mock . IdempotencyRepository

type IdempotencyRepository interface {
	InsertIfNotExists(ctx context.Context, db *gorm.DB, key, consumerGroup, topic string, partition int32, offset int64) (bool, error)
	Delete(ctx context.Context, db *gorm.DB, key, consumerGroup string) error
	DeleteOlderThan(ctx context.Context, db *gorm.DB, age time.Duration) (int64, error)
}

var _ IdempotencyRepository = &IdempotencyRepositoryImpl{}

type IdempotencyRepositoryImpl struct {
	Cfg *config.Config
}

func NewIdempotencyRepository(cfg *config.Config) *IdempotencyRepositoryImpl {
	return &IdempotencyRepositoryImpl{
		Cfg: cfg,
	}
}
