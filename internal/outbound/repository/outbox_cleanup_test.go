package repository_test

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestDeleteProducedOlderThan_DeletesOldProducedRowsInBoundedBatch
// proves cleanup is a bounded hard delete of old produced rows only:
// the status argument is the single produced gate (pending and dead
// rows never match), the age gate is updated_at before the cutoff
// (recent produced rows stay), and LIMIT plus SKIP LOCKED keep one
// batch short without touching rows an in-flight poller transaction
// still holds.
func TestDeleteProducedOlderThan_DeletesOldProducedRowsInBoundedBatch(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	repo := &repository.OutboxRepositoryImpl{}

	cutoff := time.Unix(1_700_000_000, 0)
	mockDB.ExpectExec(`WITH stale AS \(SELECT id FROM outboxes WHERE status = \$1 AND updated_at < \$2 ORDER BY updated_at,id LIMIT \$3 FOR UPDATE SKIP LOCKED\) DELETE FROM outboxes WHERE id IN \(SELECT id FROM stale\)`).
		WithArgs(entity.OutboxStatusProduced, cutoff, 500).
		WillReturnResult(sqlmock.NewResult(0, 500))

	deleted, err := repo.DeleteProducedOlderThan(context.Background(), gormDB, cutoff, 500)
	require.NoError(t, err)
	assert.Equal(t, int64(500), deleted)
	require.NoError(t, mockDB.ExpectationsWereMet())
}

// TestDeleteProducedOlderThan_NonPositiveLimitDeletesNothing proves a
// non-positive limit deletes nothing rather than degrade into an
// unbounded delete: no statement is issued at all.
func TestDeleteProducedOlderThan_NonPositiveLimitDeletesNothing(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	repo := &repository.OutboxRepositoryImpl{}

	deleted, err := repo.DeleteProducedOlderThan(context.Background(), gormDB, time.Now(), -3)
	require.NoError(t, err)
	assert.Equal(t, int64(0), deleted)
	require.NoError(t, mockDB.ExpectationsWereMet())
}
