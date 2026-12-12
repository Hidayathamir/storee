package repository

import (
	"context"

	"github.com/Hidayathamir/storee/internal/entity"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryOutbox.go -pkg=mock . OutboxRepository

type OutboxRepository interface {
	Insert(ctx context.Context, db *gorm.DB, outbox *entity.Outbox) error
	FindPending(ctx context.Context, db *gorm.DB, outboxes *entity.OutboxList, limit int) error
	MarkProduced(ctx context.Context, db *gorm.DB, ids []int64) error
}
