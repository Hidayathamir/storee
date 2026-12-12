package idempotencyusecase

import (
	"context"
	"time"

	"github.com/Hidayathamir/storee/pkg/errkit"
)

func (u *IdempotencyUsecaseImpl) InsertIfNotExists(ctx context.Context, key, consumerGroup, topic string, partition int32, offset int64) (bool, error) {
	isNew, err := u.IdempotencyRepository.InsertIfNotExists(ctx, u.DB, key, consumerGroup, topic, partition, offset)
	if err != nil {
		return false, errkit.AddFuncName(err, "idempotencyusecase.(*IdempotencyUsecaseImpl).InsertIfNotExists")
	}
	return isNew, nil
}

// Delete removes the de-dup row for one key so a redelivered record whose
// handler failed can run again instead of being skipped as a duplicate.
func (u *IdempotencyUsecaseImpl) Delete(ctx context.Context, key, consumerGroup string) error {
	if err := u.IdempotencyRepository.Delete(ctx, u.DB, key, consumerGroup); err != nil {
		return errkit.AddFuncName(err, "idempotencyusecase.(*IdempotencyUsecaseImpl).Delete")
	}
	return nil
}

func (u *IdempotencyUsecaseImpl) DeleteOlderThan(ctx context.Context, age time.Duration) (int64, error) {
	deleted, err := u.IdempotencyRepository.DeleteOlderThan(ctx, u.DB, age)
	if err != nil {
		return 0, errkit.AddFuncName(err, "idempotencyusecase.(*IdempotencyUsecaseImpl).DeleteOlderThan")
	}
	return deleted, nil
}
