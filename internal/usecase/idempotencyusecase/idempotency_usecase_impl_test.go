package idempotencyusecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestIdempotencyUsecaseImpl_InsertIfNotExists_New(t *testing.T) {
	f := newIdempotencyUsecase(t)

	f.Repo.InsertIfNotExistsFunc = func(ctx context.Context, db *gorm.DB, key string, consumerGroup string, topic string, partition int32, offset int64) (bool, error) {
		require.Equal(t, "key-1", key)
		require.Equal(t, "group-a", consumerGroup)
		require.Equal(t, "topic-a", topic)
		require.Equal(t, int32(2), partition)
		require.Equal(t, int64(42), offset)
		return true, nil
	}

	isNew, err := f.Usecase.InsertIfNotExists(context.Background(), "key-1", "group-a", "topic-a", 2, 42)
	require.NoError(t, err)
	assert.True(t, isNew)
}

func TestIdempotencyUsecaseImpl_InsertIfNotExists_Duplicate(t *testing.T) {
	f := newIdempotencyUsecase(t)

	f.Repo.InsertIfNotExistsFunc = func(ctx context.Context, db *gorm.DB, key string, consumerGroup string, topic string, partition int32, offset int64) (bool, error) {
		return false, nil
	}

	isNew, err := f.Usecase.InsertIfNotExists(context.Background(), "key-1", "group-a", "topic-a", 2, 42)
	require.NoError(t, err)
	assert.False(t, isNew)
}

func TestIdempotencyUsecaseImpl_InsertIfNotExists_Fail(t *testing.T) {
	f := newIdempotencyUsecase(t)

	repoErr := errors.New("insert failed")
	f.Repo.InsertIfNotExistsFunc = func(ctx context.Context, db *gorm.DB, key string, consumerGroup string, topic string, partition int32, offset int64) (bool, error) {
		return false, repoErr
	}

	isNew, err := f.Usecase.InsertIfNotExists(context.Background(), "key-1", "group-a", "topic-a", 2, 42)
	require.Error(t, err)
	assert.False(t, isNew)
	assert.ErrorIs(t, err, repoErr)
	assert.Contains(t, err.Error(), "idempotencyusecase.(*IdempotencyUsecaseImpl).InsertIfNotExists")
}

func TestIdempotencyUsecaseImpl_DeleteOlderThan_Success(t *testing.T) {
	f := newIdempotencyUsecase(t)

	f.Repo.DeleteOlderThanFunc = func(ctx context.Context, db *gorm.DB, age time.Duration) (int64, error) {
		require.Equal(t, 24*time.Hour, age)
		return 7, nil
	}

	deleted, err := f.Usecase.DeleteOlderThan(context.Background(), 24*time.Hour)
	require.NoError(t, err)
	assert.Equal(t, int64(7), deleted)
}

func TestIdempotencyUsecaseImpl_DeleteOlderThan_Fail(t *testing.T) {
	f := newIdempotencyUsecase(t)

	repoErr := errors.New("delete failed")
	f.Repo.DeleteOlderThanFunc = func(ctx context.Context, db *gorm.DB, age time.Duration) (int64, error) {
		return 0, repoErr
	}

	deleted, err := f.Usecase.DeleteOlderThan(context.Background(), 24*time.Hour)
	require.Error(t, err)
	assert.Equal(t, int64(0), deleted)
	assert.ErrorIs(t, err, repoErr)
	assert.Contains(t, err.Error(), "idempotencyusecase.(*IdempotencyUsecaseImpl).DeleteOlderThan")
}

func TestIdempotencyUsecaseImpl_Delete_Success(t *testing.T) {
	f := newIdempotencyUsecase(t)

	f.Repo.DeleteFunc = func(ctx context.Context, db *gorm.DB, key string, consumerGroup string) error {
		require.Equal(t, "key-1", key)
		require.Equal(t, "group-a", consumerGroup)
		return nil
	}

	require.NoError(t, f.Usecase.Delete(context.Background(), "key-1", "group-a"))
}

func TestIdempotencyUsecaseImpl_Delete_Fail(t *testing.T) {
	f := newIdempotencyUsecase(t)

	repoErr := errors.New("delete row failed")
	f.Repo.DeleteFunc = func(ctx context.Context, db *gorm.DB, key string, consumerGroup string) error {
		return repoErr
	}

	err := f.Usecase.Delete(context.Background(), "key-1", "group-a")
	require.ErrorIs(t, err, repoErr)
	assert.Contains(t, err.Error(), "idempotencyusecase.(*IdempotencyUsecaseImpl).Delete")
}
