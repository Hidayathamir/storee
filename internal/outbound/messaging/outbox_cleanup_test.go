package messaging_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/outbound/messaging"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type cleanupCall struct {
	cutoff time.Time
	limit  int
}

func newCleanupProducer(t *testing.T, cfg *config.Config, results []int64, calls *[]cleanupCall, batches int) *messaging.OutboxProducerImpl {
	t.Helper()

	sqlDB, mockDB, err := sqlmock.New()
	require.NoError(t, err)
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB, PreferSimpleProtocol: true}), &gorm.Config{})
	require.NoError(t, err)
	for range batches {
		mockDB.ExpectBegin()
		mockDB.ExpectCommit()
	}
	t.Cleanup(func() { require.NoError(t, mockDB.ExpectationsWereMet()) })

	idx := 0
	repo := &mock.OutboxRepositoryMock{
		DeleteProducedOlderThanFunc: func(_ context.Context, _ *gorm.DB, cutoff time.Time, limit int) (int64, error) {
			*calls = append(*calls, cleanupCall{cutoff: cutoff, limit: limit})
			if idx >= len(results) {
				return 0, nil
			}
			n := results[idx]
			idx++
			return n, nil
		},
	}

	return &messaging.OutboxProducerImpl{Cfg: cfg, DB: db, OutboxRepository: repo}
}

// TestCleanupProduced_LoopsFullBatchesAndStopsOnPartial proves cleanup
// repeats after a full batch (backlog may remain) and stops after a
// partial batch (backlog drained). The reason the cutoff assertion
// uses now minus retention is because recently produced rows survive.
func TestCleanupProduced_LoopsFullBatchesAndStopsOnPartial(t *testing.T) {
	cfg := config.NewConfig()
	cfg.Set(config.OutboxProducedRetentionSeconds, 3600)
	cfg.Set(config.OutboxCleanupBatchSize, 2)

	var calls []cleanupCall
	impl := newCleanupProducer(t, cfg, []int64{2, 1}, &calls, 2)

	start := time.Now()
	deleted, err := impl.CleanupProduced(context.Background())
	end := time.Now()

	require.NoError(t, err)
	assert.Equal(t, int64(3), deleted)
	require.Len(t, calls, 2)
	for _, c := range calls {
		assert.Equal(t, 2, c.limit)
		assert.False(t, c.cutoff.Before(start.Add(-3600*time.Second)), "cutoff must be now-retention")
		assert.False(t, c.cutoff.After(end.Add(-3600*time.Second)), "cutoff must be now-retention")
	}
}

// TestCleanupProduced_BoundedBatchesPerRun proves one run deletes at
// most a fixed number of batches, so a huge backlog drains over
// successive hourly runs instead of one long locking sweep.
func TestCleanupProduced_BoundedBatchesPerRun(t *testing.T) {
	cfg := config.NewConfig()
	cfg.Set(config.OutboxCleanupBatchSize, 2)

	var calls []cleanupCall
	results := make([]int64, 30)
	for i := range results {
		results[i] = 2
	}
	impl := newCleanupProducer(t, cfg, results, &calls, 20)

	deleted, err := impl.CleanupProduced(context.Background())
	require.NoError(t, err)
	assert.Equal(t, int64(40), deleted, "20 batches of 2 per run")
	assert.Len(t, calls, 20)
}

// TestCleanupProduced_DisabledWhenRetentionNegative proves a negative
// retention disables cleanup (audit hold) without touching the DB.
func TestCleanupProduced_DisabledWhenRetentionNegative(t *testing.T) {
	cfg := config.NewConfig()
	cfg.Set(config.OutboxProducedRetentionSeconds, -1)

	var calls []cleanupCall
	impl := newCleanupProducer(t, cfg, []int64{5}, &calls, 0)

	deleted, err := impl.CleanupProduced(context.Background())
	require.NoError(t, err)
	assert.Equal(t, int64(0), deleted)
	assert.Empty(t, calls)
}

func TestCleanupProduced_PropagatesRepositoryError(t *testing.T) {
	cfg := config.NewConfig()
	cfg.Set(config.OutboxCleanupBatchSize, 2)

	sqlDB, mockDB, err := sqlmock.New()
	require.NoError(t, err)
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB, PreferSimpleProtocol: true}), &gorm.Config{})
	require.NoError(t, err)
	mockDB.MatchExpectationsInOrder(false)
	mockDB.ExpectBegin()
	mockDB.ExpectRollback()

	repo := &mock.OutboxRepositoryMock{
		DeleteProducedOlderThanFunc: func(_ context.Context, _ *gorm.DB, _ time.Time, _ int) (int64, error) {
			return 0, errors.New("db down")
		},
	}
	impl := &messaging.OutboxProducerImpl{Cfg: cfg, DB: db, OutboxRepository: repo}

	_, err = impl.CleanupProduced(context.Background())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "messaging.(*OutboxProducerImpl).CleanupProduced")
}
