package repository

import (
	"context"
	"time"

	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryIdempotency.go -pkg=mock . IdempotencyRepository

type IdempotencyRepository interface {
	InsertIfNotExists(ctx context.Context, db *gorm.DB, key, consumerGroup, topic string, partition int32, offset int64) (bool, error)
	DeleteOlderThan(ctx context.Context, db *gorm.DB, age time.Duration) (int64, error)
}
