package idempotencyusecase

import (
	"context"
	"time"

	"github.com/Hidayathamir/storee/pkg/ctx/ctxtx"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/sirupsen/logrus"
)

func (u *IdempotencyUsecaseImpl) InsertIfNotExists(ctx context.Context, key, consumerGroup, topic string, partition int32, offset int64) (bool, error) {
	isNew, err := u.IdempotencyRepository.InsertIfNotExists(ctx, u.DB, key, consumerGroup, topic, partition, offset)
	if err != nil {
		return false, errkit.AddFuncName(err, "idempotencyusecase.(*IdempotencyUsecaseImpl).InsertIfNotExists")
	}
	return isNew, nil
}

// RunDedupeTx inserts the de-dup row and runs fn inside one transaction, so a
// crash or handler error rolls both back together and redelivery re-runs fn.
// Begin/insert infra errors fail open: fn runs on the bare ctx and its error
// is returned. Hooks registered via ctxtx.AfterCommit run after commit.
// The in-tx repository calls sit behind DBRetry decorators; a failed statement
// aborts the Postgres tx (25P02) so that retry only delays the error — Kafka
// redelivery is the real retry.
func (u *IdempotencyUsecaseImpl) RunDedupeTx(ctx context.Context, m Meta, fn func(ctx context.Context) error) (bool, error) {
	tx := u.DB.Begin()
	if tx.Error != nil {
		logkit.Logger.WithContext(ctx).WithError(tx.Error).WithFields(m.logFields()).Error("idempotency tx begin failed, processing without tx")
		if fnErr := fn(ctx); fnErr != nil {
			return false, errkit.AddFuncName(fnErr, "idempotencyusecase.(*IdempotencyUsecaseImpl).RunDedupeTx")
		}
		return false, nil
	}

	finished := false
	defer func() {
		if !finished {
			_ = tx.Rollback().Error
		}
	}()

	txCtx := ctxtx.WithTx(ctx, tx)
	isNew, err := u.IdempotencyRepository.InsertIfNotExists(txCtx, tx, m.Key, m.ConsumerGroup, m.Topic, m.Partition, m.Offset)
	if err != nil {
		logkit.Logger.WithContext(ctx).WithError(err).WithFields(m.logFields()).Error("idempotency insert failed, processing without tx")
		_ = tx.Rollback().Error
		finished = true
		if fnErr := fn(ctx); fnErr != nil {
			return false, errkit.AddFuncName(fnErr, "idempotencyusecase.(*IdempotencyUsecaseImpl).RunDedupeTx")
		}
		return false, nil
	}

	if !isNew {
		return true, nil
	}

	if fnErr := fn(txCtx); fnErr != nil {
		return false, errkit.AddFuncName(fnErr, "idempotencyusecase.(*IdempotencyUsecaseImpl).RunDedupeTx")
	}

	if err := tx.Commit().Error; err != nil {
		logkit.Logger.WithContext(ctx).WithError(err).WithFields(m.logFields()).Error("idempotency tx commit outcome unknown")
		return false, errkit.AddFuncName(err, "idempotencyusecase.(*IdempotencyUsecaseImpl).RunDedupeTx")
	}
	finished = true

	ctxtx.RunAfterCommitHooks(txCtx)
	return false, nil
}

func (u *IdempotencyUsecaseImpl) DeleteOlderThan(ctx context.Context, age time.Duration) (int64, error) {
	deleted, err := u.IdempotencyRepository.DeleteOlderThan(ctx, u.DB, age)
	if err != nil {
		return 0, errkit.AddFuncName(err, "idempotencyusecase.(*IdempotencyUsecaseImpl).DeleteOlderThan")
	}
	return deleted, nil
}

// logFields returns the identifying fields of one de-dup record for logs.
func (m Meta) logFields() logrus.Fields {
	return logrus.Fields{
		"idempotency_key": m.Key,
		"consumer_group":  m.ConsumerGroup,
		"topic":           m.Topic,
		"partition":       m.Partition,
		"record_offset":   m.Offset,
	}
}
