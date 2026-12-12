package idempotencyusecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/idempotencyusecase"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewIdempotencyUsecaseMwLogger(t *testing.T) {
	u := idempotencyusecase.NewIdempotencyUsecaseMwLogger(&mock.IdempotencyUsecaseMock{})
	require.NotEmpty(t, u)
}

func TestIdempotencyUsecaseMwLogger_InsertIfNotExists(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.IdempotencyUsecaseMock{}
	u := &idempotencyusecase.IdempotencyUsecaseMwLogger{Next: next}
	next.InsertIfNotExistsFunc = func(ctx context.Context, key string, consumerGroup string, topic string, partition int32, offset int64) (bool, error) {
		require.Equal(t, "key-1", key)
		require.Equal(t, "group-a", consumerGroup)
		require.Equal(t, "topic-a", topic)
		require.Equal(t, int32(2), partition)
		require.Equal(t, int64(42), offset)
		return true, nil
	}

	isNew, err := u.InsertIfNotExists(context.Background(), "key-1", "group-a", "topic-a", 2, 42)
	require.NoError(t, err)
	assert.True(t, isNew)
}

func TestIdempotencyUsecaseMwLogger_InsertIfNotExists_Fail(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.IdempotencyUsecaseMock{}
	u := &idempotencyusecase.IdempotencyUsecaseMwLogger{Next: next}
	nextErr := errors.New("insert failed")
	next.InsertIfNotExistsFunc = func(ctx context.Context, key string, consumerGroup string, topic string, partition int32, offset int64) (bool, error) {
		return false, nextErr
	}

	isNew, err := u.InsertIfNotExists(context.Background(), "key-1", "group-a", "topic-a", 2, 42)
	require.ErrorIs(t, err, nextErr)
	assert.False(t, isNew)
}

func TestIdempotencyUsecaseMwLogger_DeleteOlderThan(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.IdempotencyUsecaseMock{}
	u := &idempotencyusecase.IdempotencyUsecaseMwLogger{Next: next}
	next.DeleteOlderThanFunc = func(ctx context.Context, age time.Duration) (int64, error) {
		require.Equal(t, 24*time.Hour, age)
		return 7, nil
	}

	deleted, err := u.DeleteOlderThan(context.Background(), 24*time.Hour)
	require.NoError(t, err)
	assert.Equal(t, int64(7), deleted)
}

func TestIdempotencyUsecaseMwLogger_DeleteOlderThan_Fail(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.IdempotencyUsecaseMock{}
	u := &idempotencyusecase.IdempotencyUsecaseMwLogger{Next: next}
	nextErr := errors.New("delete failed")
	next.DeleteOlderThanFunc = func(ctx context.Context, age time.Duration) (int64, error) {
		return 0, nextErr
	}

	deleted, err := u.DeleteOlderThan(context.Background(), 24*time.Hour)
	require.ErrorIs(t, err, nextErr)
	assert.Equal(t, int64(0), deleted)
}

func TestIdempotencyUsecaseMwLogger_Delete(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.IdempotencyUsecaseMock{}
	u := &idempotencyusecase.IdempotencyUsecaseMwLogger{Next: next}
	next.DeleteFunc = func(ctx context.Context, key string, consumerGroup string) error {
		require.Equal(t, "key-1", key)
		require.Equal(t, "group-a", consumerGroup)
		return nil
	}

	require.NoError(t, u.Delete(context.Background(), "key-1", "group-a"))
}

func TestIdempotencyUsecaseMwLogger_Delete_Fail(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.IdempotencyUsecaseMock{}
	u := &idempotencyusecase.IdempotencyUsecaseMwLogger{Next: next}
	nextErr := errors.New("delete failed")
	next.DeleteFunc = func(ctx context.Context, key string, consumerGroup string) error {
		return nextErr
	}

	require.ErrorIs(t, u.Delete(context.Background(), "key-1", "group-a"), nextErr)
}
