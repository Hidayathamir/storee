package repository

import (
	"context"
	"time"

	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/column"
	"github.com/Hidayathamir/storee/pkg/constant/table"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (r *IdempotencyRepositoryImpl) Exists(ctx context.Context, db *gorm.DB, key, consumerGroup string) (bool, error) {
	var total int64
	err := db.WithContext(ctx).
		Table(table.MessageIdempotency).
		Where(column.IdempotencyKey.Eq(key)).
		Where(column.ConsumerGroup.Eq(consumerGroup)).
		Count(&total).Error
	if err != nil {
		return false, errkit.AddFuncName(err, "repository.(*IdempotencyRepositoryImpl).Exists")
	}
	return total > 0, nil
}

func (r *IdempotencyRepositoryImpl) InsertIfNotExists(ctx context.Context, db *gorm.DB, key, consumerGroup, topic string, partition int32, offset int64) (bool, error) {
	record := entity.MessageIdempotency{
		IdempotencyKey: key,
		ConsumerGroup:  consumerGroup,
		Topic:          topic,
		Partition:      partition,
		RecordOffset:   offset,
	}

	result := db.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(&record)
	if result.Error != nil {
		return false, errkit.AddFuncName(result.Error, "repository.(*IdempotencyRepositoryImpl).InsertIfNotExists")
	}

	return result.RowsAffected > 0, nil
}

func (r *IdempotencyRepositoryImpl) DeleteOlderThan(ctx context.Context, db *gorm.DB, age time.Duration) (int64, error) {
	cutoff := time.Now().Add(-age)

	result := db.WithContext(ctx).
		Where("processed_at < ?", cutoff).
		Delete(&entity.MessageIdempotency{})
	if result.Error != nil {
		return 0, errkit.AddFuncName(result.Error, "repository.(*IdempotencyRepositoryImpl).DeleteOlderThan")
	}

	return result.RowsAffected, nil
}
