package messaging_test

import (
	"context"
	"testing"

	"github.com/Hidayathamir/storee/internal/inbound/messaging"
	"github.com/Hidayathamir/storee/internal/usecase/idempotencyusecase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/twmb/franz-go/pkg/kgo"
)

// TestIdempotencyCrashAfterDedupeInsert_RedeliveryMustExecute simulates a
// process crash (panic) mid-handler inside the de-dup transaction. The fake
// only commits after fn returns nil, so the panic rolls back and nothing is
// marked processed. In production callHandler converts the panic to a
// non-retryable error routed to the DLQ (consumer.go), so the record is not
// auto-redelivered — but a DLQ replay now runs the handler instead of
// duplicate-skipping it. The old wrapper left the autocommit de-dup row
// behind, so a replay lost the message.
func TestIdempotencyCrashAfterDedupeInsert_RedeliveryMustExecute(t *testing.T) {
	committed := map[string]bool{}
	usecase := transactionalFake(t, committed)
	usecase.RunDedupeTxFunc = func(_ context.Context, m idempotencyusecase.Meta, fn func(ctx context.Context) error) (bool, error) {
		if committed[m.Key] {
			return true, nil
		}
		if err := fn(context.Background()); err != nil {
			return false, err
		}
		committed[m.Key] = true
		return false, nil
	}

	runs := 0
	crashed := false
	handler := messaging.IdempotencyHandlerSingle(usecase, "group-crash", func(_ context.Context, _ *kgo.Record) error {
		runs++
		if !crashed {
			crashed = true
			panic("simulated process crash mid-handler")
		}
		return nil
	})

	record := recordWithKey("crash-key-1")
	require.Panics(t, func() {
		_ = handler(context.Background(), record)
	})
	assert.False(t, committed["crash-key-1"], "panic must not commit the de-dup row")

	require.NoError(t, handler(context.Background(), record))
	assert.Equal(t, 2, runs, "redelivery after crash must execute handler, not duplicate-skip (message lost)")
}
