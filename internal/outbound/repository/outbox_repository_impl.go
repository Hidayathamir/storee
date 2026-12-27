package repository

import (
	"context"
	"time"

	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/column"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (r *OutboxRepositoryImpl) Insert(ctx context.Context, db *gorm.DB, outbox *entity.Outbox) error {
	err := db.WithContext(ctx).Create(outbox).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*OutboxRepositoryImpl).Insert")
	}
	return nil
}

// FindPending returns due pending rows in insertion order.
//
// A row is due when it has no next_attempt_at or that time has passed, so a
// backed-off poison row stops consuming batch slots. A row is also held back
// when an earlier row for the same (topic, key) is still waiting (pending but
// not yet due, or dead): producing the successor first would overtake the
// predecessor on the entity's partition. Empty-key rows have no partition
// ordering to protect and are never held back.
//
// A dead predecessor blocks its successors indefinitely by design: ordering
// wins over per-key liveness. Recovery is manual — fix the cause, then reset
// the dead row (status='pending', attempt_count=0, next_attempt_at=NULL,
// last_error=NULL); successors flow again in order. Never reset a dead row
// whose successors were already produced by other means: replay reorders.
//
// Ordering across instances needs exactly one outbox poller: SKIP LOCKED
// skips a due predecessor locked by another poller, so a second instance
// could fetch and produce a successor first.
func (r *OutboxRepositoryImpl) FindPending(ctx context.Context, db *gorm.DB, outboxes *entity.OutboxList, limit int) error {
	now := time.Now()

	blocked := "NOT EXISTS (SELECT 1 FROM " + tableName() + " o2" +
		" WHERE o2." + column.Topic.Str() + " = " + tableName() + "." + column.Topic.Str() +
		" AND o2." + column.Key.Str() + " = " + tableName() + "." + column.Key.Str() +
		" AND o2." + column.Key.Str() + " <> ''" +
		" AND o2." + column.ID.Str() + " < " + tableName() + "." + column.ID.Str() +
		" AND (o2." + column.Status.Str() + " = ?" +
		" OR (o2." + column.Status.Str() + " = ? AND o2." + column.NextAttemptAt.Str() + " IS NOT NULL AND o2." + column.NextAttemptAt.Str() + " > ?))))"

	err := db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
		Where(column.Status.Eq(entity.OutboxStatusPending)).
		Where(column.NextAttemptAt.Str()+" IS NULL OR "+column.NextAttemptAt.Str()+" <= ?", now).
		Where(blocked, entity.OutboxStatusDead, entity.OutboxStatusPending, now).
		Order(column.CreatedAt.Str()).
		Order(column.ID.Str()).
		Limit(limit).
		Find(outboxes).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*OutboxRepositoryImpl).FindPending")
	}
	return nil
}

func tableName() string {
	return (&entity.Outbox{}).TableName()
}

// RecordFailure persists one failed produce attempt on the row: the new
// attempt count, the status to store (pending while retryable, dead once the
// row is terminal), the next due time (nil once dead) and the last error text.
// The row always stays in the table; dead is queryable state, never a delete.
func (r *OutboxRepositoryImpl) RecordFailure(ctx context.Context, db *gorm.DB, id int64, status string, attempts int, nextAttemptAt *time.Time, lastError string) error {
	err := db.WithContext(ctx).
		Model(&entity.Outbox{}).
		Where(column.ID.Eq(id)).
		Updates(map[string]any{
			column.AttemptCount.Str():  attempts,
			column.Status.Str():        status,
			column.NextAttemptAt.Str(): nextAttemptAt,
			column.LastError.Str():     lastError,
		}).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*OutboxRepositoryImpl).RecordFailure")
	}
	return nil
}

// DeleteProducedOlderThan hard-deletes at most limit produced rows whose
// updated_at (the MarkProduced write time) is before cutoff. Pending and
// dead rows never match the status gate, and SKIP LOCKED skips rows an
// in-flight poller transaction still holds, so cleanup never waits on or
// races the produce cycle. Callers run each batch in its own transaction.
func (r *OutboxRepositoryImpl) DeleteProducedOlderThan(ctx context.Context, db *gorm.DB, cutoff time.Time, limit int) (int64, error) {
	if limit <= 0 {
		return 0, nil
	}

	// The reason cleanup is a hard delete is because the entity's
	// DeletedAt would make Delete a soft delete, which does not bound
	// table growth.
	query := "WITH stale AS (SELECT " + column.ID.Str() + " FROM " + tableName() +
		" WHERE " + column.Status.Str() + " = ? AND " + column.UpdatedAt.Str() + " < ? ORDER BY " +
		column.UpdatedAt.Str() + "," + column.ID.Str() + " LIMIT ? FOR UPDATE SKIP LOCKED) DELETE FROM " +
		tableName() + " WHERE " + column.ID.Str() + " IN (SELECT " + column.ID.Str() + " FROM stale)"

	result := db.WithContext(ctx).Exec(query, entity.OutboxStatusProduced, cutoff, limit)
	if result.Error != nil {
		return 0, errkit.AddFuncName(result.Error, "repository.(*OutboxRepositoryImpl).DeleteProducedOlderThan")
	}
	return result.RowsAffected, nil
}

func (r *OutboxRepositoryImpl) MarkProduced(ctx context.Context, db *gorm.DB, ids []int64) error {
	err := db.WithContext(ctx).
		Model(&entity.Outbox{}).
		Where(column.ID.In(ids)).
		Update(column.Status.Str(), entity.OutboxStatusProduced).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*OutboxRepositoryImpl).MarkProduced")
	}
	return nil
}
