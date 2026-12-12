package messaging_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Hidayathamir/storee/internal/inbound/messaging"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/twmb/franz-go/pkg/kgo"
)

func fakeUsecase(t *testing.T) *mock.IdempotencyUsecaseMock {
	t.Helper()
	return &mock.IdempotencyUsecaseMock{}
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

func TestIdempotencyHandlerSingle_HandlerErrorDeletesRow_AndRedeliveryExecutes(t *testing.T) {
	usecase := fakeUsecase(t)
	rows := map[string]bool{}
	usecase.InsertIfNotExistsFunc = func(_ context.Context, key string, _ string, _ string, _ int32, _ int64) (bool, error) {
		if rows[key] {
			return false, nil
		}
		rows[key] = true
		return true, nil
	}
	usecase.DeleteFunc = func(_ context.Context, key string, _ string) error {
		delete(rows, key)
		return nil
	}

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
	assert.False(t, rows["key-1"], "failed handler must clear its de-dup row")

	require.NoError(t, handler(context.Background(), record))
	assert.Equal(t, 2, runs, "redelivery after handler failure must execute, not duplicate-skip")
}

func TestIdempotencyHandlerSingle_HandlerSuccessKeepsRow_AndDuplicateSkips(t *testing.T) {
	usecase := fakeUsecase(t)
	rows := map[string]bool{}
	usecase.InsertIfNotExistsFunc = func(_ context.Context, key string, _ string, _ string, _ int32, _ int64) (bool, error) {
		if rows[key] {
			return false, nil
		}
		rows[key] = true
		return true, nil
	}
	usecase.DeleteFunc = func(_ context.Context, _ string, _ string) error {
		require.Fail(t, "successful handler must not delete the de-dup row")
		return nil
	}

	runs := 0
	handler := messaging.IdempotencyHandlerSingle(usecase, "group-a", func(_ context.Context, _ *kgo.Record) error {
		runs++
		return nil
	})

	record := recordWithKey("key-2")
	require.NoError(t, handler(context.Background(), record))
	require.NoError(t, handler(context.Background(), record))
	assert.Equal(t, 1, runs)
}

func TestIdempotencyHandlerSingle_DeleteFailureStillReturnsHandlerError(t *testing.T) {
	usecase := fakeUsecase(t)
	usecase.InsertIfNotExistsFunc = func(_ context.Context, _ string, _ string, _ string, _ int32, _ int64) (bool, error) {
		return true, nil
	}
	usecase.DeleteFunc = func(_ context.Context, _ string, _ string) error {
		return errors.New("delete boom")
	}

	handlerErr := errors.New("handler boom")
	handler := messaging.IdempotencyHandlerSingle(usecase, "group-a", func(_ context.Context, _ *kgo.Record) error {
		return handlerErr
	})

	assert.ErrorIs(t, handler(context.Background(), recordWithKey("key-3")), handlerErr)
}

func TestIdempotencyHandlerBatch_HandlerErrorDeletesAttemptedRows(t *testing.T) {
	usecase := fakeUsecase(t)
	rows := map[string]bool{}
	usecase.InsertIfNotExistsFunc = func(_ context.Context, key string, _ string, _ string, _ int32, _ int64) (bool, error) {
		if rows[key] {
			return false, nil
		}
		rows[key] = true
		return true, nil
	}
	deleted := []string{}
	usecase.DeleteFunc = func(_ context.Context, key string, _ string) error {
		delete(rows, key)
		deleted = append(deleted, key)
		return nil
	}

	handler := messaging.IdempotencyHandlerBatch(usecase, "group-b", func(_ context.Context, _ []*kgo.Record) error {
		return errors.New("batch boom")
	})

	batch := []*kgo.Record{recordWithKey("key-4"), recordWithKey("key-5")}
	require.Error(t, handler(context.Background(), batch))
	assert.ElementsMatch(t, []string{"key-4", "key-5"}, deleted)
	assert.Empty(t, rows)
}

func TestIdempotencyHandlerBatch_HandlerSuccessKeepsRows(t *testing.T) {
	usecase := fakeUsecase(t)
	usecase.InsertIfNotExistsFunc = func(_ context.Context, _ string, _ string, _ string, _ int32, _ int64) (bool, error) {
		return true, nil
	}
	usecase.DeleteFunc = func(_ context.Context, _ string, _ string) error {
		require.Fail(t, "successful batch must not delete de-dup rows")
		return nil
	}

	handler := messaging.IdempotencyHandlerBatch(usecase, "group-b", func(_ context.Context, records []*kgo.Record) error {
		assert.Len(t, records, 2)
		return nil
	})

	batch := []*kgo.Record{recordWithKey("key-6"), recordWithKey("key-7")}
	require.NoError(t, handler(context.Background(), batch))
}
