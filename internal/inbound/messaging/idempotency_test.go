package messaging_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Hidayathamir/storee/internal/inbound/messaging"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/idempotencyusecase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/twmb/franz-go/pkg/kgo"
)

// transactionalFake wires an IdempotencyUsecaseMock to simulate the real
// RunDedupeTx semantics: the committed set only changes when fn succeeds, so
// a handler error or a panic rolls back and redelivery re-runs fn.
func transactionalFake(t *testing.T, committed map[string]bool) *mock.IdempotencyUsecaseMock {
	t.Helper()
	usecase := &mock.IdempotencyUsecaseMock{}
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
	usecase.InsertIfNotExistsFunc = func(_ context.Context, key string, _ string, _ string, _ int32, _ int64) (bool, error) {
		if committed[key] {
			return false, nil
		}
		committed[key] = true
		return true, nil
	}
	return usecase
}

func recordWithKey(key string) *kgo.Record {
	return &kgo.Record{
		Key:    []byte("k"),
		Value:  []byte("v"),
		Topic:  "user.followed",
		Offset: 5,
		Headers: []kgo.RecordHeader{
			{Key: "x-idempotency-key", Value: []byte(key)},
		},
	}
}

func recordWithoutKey() *kgo.Record {
	return &kgo.Record{Key: []byte("k"), Value: []byte("v"), Topic: "user.followed", Offset: 5}
}

func TestIdempotencyHandlerSingle_HandlerSuccessKeepsRow_AndDuplicateSkips(t *testing.T) {
	committed := map[string]bool{}
	usecase := transactionalFake(t, committed)

	runs := 0
	handler := messaging.IdempotencyHandlerSingle(usecase, "group-a", func(_ context.Context, _ *kgo.Record) error {
		runs++
		return nil
	})

	record := recordWithKey("key-2")
	require.NoError(t, handler(context.Background(), record))
	require.NoError(t, handler(context.Background(), record))
	assert.Equal(t, 1, runs)
	assert.True(t, committed["key-2"])
}

func TestIdempotencyHandlerSingle_HandlerError_RedeliveryExecutes(t *testing.T) {
	committed := map[string]bool{}
	usecase := transactionalFake(t, committed)

	failNext := true
	runs := 0
	handler := messaging.IdempotencyHandlerSingle(usecase, "group-a", func(_ context.Context, _ *kgo.Record) error {
		runs++
		if failNext {
			failNext = false
			return errors.New("handler boom")
		}
		return nil
	})

	record := recordWithKey("key-1")
	require.Error(t, handler(context.Background(), record))
	assert.False(t, committed["key-1"], "failed handler must roll back its de-dup row")

	require.NoError(t, handler(context.Background(), record))
	assert.Equal(t, 2, runs, "redelivery after handler failure must execute, not duplicate-skip")
}

func TestIdempotencyHandlerSingle_MissingKeyRunsBare(t *testing.T) {
	committed := map[string]bool{}
	usecase := transactionalFake(t, committed)
	usecase.RunDedupeTxFunc = func(_ context.Context, _ idempotencyusecase.Meta, _ func(ctx context.Context) error) (bool, error) {
		require.Fail(t, "missing key must not enter RunDedupeTx")
		return false, nil
	}

	runs := 0
	handler := messaging.IdempotencyHandlerSingle(usecase, "group-a", func(_ context.Context, _ *kgo.Record) error {
		runs++
		return nil
	})

	require.NoError(t, handler(context.Background(), recordWithoutKey()))
	assert.Equal(t, 1, runs)
}

type deliveryFake struct {
	*mock.IdempotencyUsecaseMock
	committed map[string]bool
}

func (f deliveryFake) IsMarked(_ context.Context, key, _ string) (bool, error) {
	return f.committed[key], nil
}

func TestIdempotencyHandlerSinglePostInsert_HandlerErrorWritesNoRow_RedeliveryRuns(t *testing.T) {
	committed := map[string]bool{}
	usecase := idempotencyusecase.NewIdempotencyUsecaseMwLogger(deliveryFake{transactionalFake(t, committed), committed})

	failNext := true
	runs := 0
	handler := messaging.IdempotencyHandlerSinglePostInsert(usecase, "group-email", func(_ context.Context, _ *kgo.Record) error {
		runs++
		if failNext {
			failNext = false
			return errors.New("send boom")
		}
		return nil
	})

	record := recordWithKey("mail-1")
	require.Error(t, handler(context.Background(), record))
	assert.False(t, committed["mail-1"], "handler error must write no de-dup row")

	require.NoError(t, handler(context.Background(), record))
	assert.Equal(t, 2, runs, "redelivery after handler failure must execute")
	assert.True(t, committed["mail-1"], "successful handler must write the de-dup row")
}

func TestIdempotencyHandlerSinglePostInsert_SuccessThenDuplicateSkipped(t *testing.T) {
	committed := map[string]bool{}
	usecase := idempotencyusecase.NewIdempotencyUsecaseMwLogger(deliveryFake{transactionalFake(t, committed), committed})

	runs := 0
	handler := messaging.IdempotencyHandlerSinglePostInsert(usecase, "group-email", func(_ context.Context, _ *kgo.Record) error {
		runs++
		return nil
	})

	record := recordWithKey("mail-2")
	require.NoError(t, handler(context.Background(), record))
	require.NoError(t, handler(context.Background(), record))
	assert.Equal(t, 1, runs)
	assert.True(t, committed["mail-2"])
}
