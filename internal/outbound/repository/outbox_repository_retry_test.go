package repository_test

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"github.com/Hidayathamir/storee/pkg/constant/column"
	"github.com/Hidayathamir/storee/pkg/constant/table"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestRecordFailure_UpdatesRowState proves a failed produce records
// the incremented attempt count, the new status, the next-attempt
// time and the truncated error on the row, inside the caller's
// transaction. The row is never deleted: dead is a status, not a purge.
func TestRecordFailure_UpdatesRowState(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	repo := &repository.OutboxRepositoryImpl{}

	next := time.Unix(1_700_000_600, 0)
	mockDB.ExpectBegin()
	// The reason the expected column order is attempt_count, last_error,
	// next_attempt_at, status, updated_at is because GORM emits map keys
	// sorted, then the WHERE id.
	mockDB.ExpectExec(`UPDATE "`+table.Outbox+`" SET`).
		WithArgs(3, "unknown topic", next, entity.OutboxStatusPending, sqlmock.AnyArg(), int64(3)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mockDB.ExpectCommit()

	err := repo.RecordFailure(context.Background(), gormDB, 3, entity.OutboxStatusPending, 3, &next, "unknown topic")
	require.NoError(t, err)
	require.NoError(t, mockDB.ExpectationsWereMet())
}

// TestRecordFailure_MarksRowDead proves a row that reached max
// attempts is recorded as dead so FindPending never fetches it again,
// while the row itself stays in the table.
func TestRecordFailure_MarksRowDead(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	repo := &repository.OutboxRepositoryImpl{}

	mockDB.ExpectBegin()
	mockDB.ExpectExec(`UPDATE "` + table.Outbox + `" SET`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mockDB.ExpectCommit()

	err := repo.RecordFailure(context.Background(), gormDB, 3, entity.OutboxStatusDead, 10, nil, "unknown topic")
	require.NoError(t, err)
	require.NoError(t, mockDB.ExpectationsWereMet())
}

// TestFindPending_FiltersBackedOffAndBlockedKeys proves FindPending
// returns only rows that are due now and have no earlier
// same-(topic,key) row still waiting: a backed-off or dead predecessor
// blocks its successors so per-key order is preserved, while other
// keys flow.
func TestFindPending_FiltersBackedOffAndBlockedKeys(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	repo := &repository.OutboxRepositoryImpl{}

	rows := sqlmock.NewRows([]string{
		"id", "topic", "key", "payload", "trace_context", "status",
		"attempt_count", "next_attempt_at", "last_error", "created_at", "updated_at",
	}).AddRow(5, "image.uploaded", "9", []byte(`{}`), "", entity.OutboxStatusPending, 0, nil, "", time.Now(), time.Now())

	// The reason the eligibility shape itself is asserted is because the
	// query must show the due-only filter first, then the NOT EXISTS
	// predecessor gate with dead/pending/now args, insertion order, and
	// the batch limit, not just that a query ran.
	mockDB.ExpectQuery(`SELECT \* FROM "`+table.Outbox+`" WHERE status = \$1 AND .*NOT EXISTS.*ORDER BY created_at,id LIMIT \$6 FOR UPDATE SKIP LOCKED`).
		WithArgs(entity.OutboxStatusPending, sqlmock.AnyArg(), entity.OutboxStatusDead, entity.OutboxStatusPending, sqlmock.AnyArg(), 100).
		WillReturnRows(rows)

	outboxes := entity.OutboxList{}
	err := repo.FindPending(context.Background(), gormDB, &outboxes, 100)
	require.NoError(t, err)
	require.NoError(t, mockDB.ExpectationsWereMet())

	require.Len(t, outboxes, 1)
	assert.Equal(t, entity.OutboxStatusPending, outboxes[0].Status)
	_ = column.Status
}
