package idempotencyusecase

import (
	"context"
	"errors"
	"time"

	"github.com/Hidayathamir/storee/pkg/ctx/ctxtx"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

// IsMarked reports whether a delivery completed for this group.
func (u *IdempotencyUsecaseImpl) IsMarked(ctx context.Context, key, consumerGroup string) (bool, error) {
	reader, ok := u.IdempotencyRepository.(interface {
		Exists(context.Context, *gorm.DB, string, string) (bool, error)
	})
	if !ok {
		return false, errkit.AddFuncName(errors.New("missing delivery marker reader"), "idempotencyusecase.(*IdempotencyUsecaseImpl).IsMarked")
	}
	marked, err := reader.Exists(ctx, u.DB, key, consumerGroup)
	if err != nil {
		return false, errkit.AddFuncName(err, "idempotencyusecase.(*IdempotencyUsecaseImpl).IsMarked")
	}
	return marked, nil
}

func (u *IdempotencyUsecaseImpl) InsertIfNotExists(ctx context.Context, key, consumerGroup, topic string, partition int32, offset int64) (bool, error) {
	isNew, err := u.IdempotencyRepository.InsertIfNotExists(ctx, u.DB, key, consumerGroup, topic, partition, offset)
	if err != nil {
		return false, errkit.AddFuncName(err, "idempotencyusecase.(*IdempotencyUsecaseImpl).InsertIfNotExists")
	}
	return isNew, nil
}

// RunDedupeTx inserts the de-dup row and runs fn inside one transaction, so a
// crash or handler error rolls both back together and redelivery re-runs fn.
// Transaction or insert failures return an error so only idempotent handlers
// retain their effects and redelivery can retry. Hooks registered via
// ctxtx.AfterCommit run after commit.
func (u *IdempotencyUsecaseImpl) RunDedupeTx(ctx context.Context, m Meta, fn func(ctx context.Context) error) (bool, error) {
	tx := u.DB.Begin()
	if tx.Error != nil {
		logkit.Logger.WithContext(ctx).WithError(tx.Error).WithFields(m.logFields()).Error("idempotency tx begin failed")
		return false, errkit.AddFuncName(tx.Error, "idempotencyusecase.(*IdempotencyUsecaseImpl).RunDedupeTx")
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
		logkit.Logger.WithContext(ctx).WithError(err).WithFields(m.logFields()).Error("idempotency insert failed")
		return false, errkit.AddFuncName(err, "idempotencyusecase.(*IdempotencyUsecaseImpl).RunDedupeTx")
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
