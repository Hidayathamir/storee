package repository

import (
	"context"
	"errors"
	"time"

	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/retrykit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

var _ IdempotencyRepository = &IdempotencyRepositoryMwLogger{}

type IdempotencyRepositoryMwLogger struct {
	Next IdempotencyRepository
}

func NewIdempotencyRepositoryMwLogger(next IdempotencyRepository) *IdempotencyRepositoryMwLogger {
	return &IdempotencyRepositoryMwLogger{
		Next: next,
	}
}

// Exists checks for a committed marker through the repository decorator.
func (r *IdempotencyRepositoryMwLogger) Exists(ctx context.Context, db *gorm.DB, key, group string) (bool, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()
	marked, err := retrykit.DBRetryWithData(ctx, func() (bool, error) {
		reader, ok := r.Next.(interface {
			Exists(context.Context, *gorm.DB, string, string) (bool, error)
		})
		if !ok {
			return false, errors.New("missing delivery marker reader")
		}
		return reader.Exists(ctx, db, key, group)
	})
	telemetry.RecordError(span, err)
	logkit.LogMw(ctx, logrus.Fields{"consumer_group": group}, err)
	return marked, err
}

func (r *IdempotencyRepositoryMwLogger) InsertIfNotExists(ctx context.Context, db *gorm.DB, key, consumerGroup, topic string, partition int32, offset int64) (bool, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	var isNew bool
	err := retrykit.DBRetry(ctx, func() error {
		var innerErr error
		isNew, innerErr = r.Next.InsertIfNotExists(ctx, db, key, consumerGroup, topic, partition, offset)
		return innerErr
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"idempotency_key": key,
		"consumer_group":  consumerGroup,
		"topic":           topic,
		"partition":       partition,
		"record_offset":   offset,
		"is_new":          isNew,
	}
	logkit.LogMw(ctx, fields, err)

	return isNew, err
}

func (r *IdempotencyRepositoryMwLogger) DeleteOlderThan(ctx context.Context, db *gorm.DB, age time.Duration) (int64, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	var deleted int64
	err := retrykit.DBRetry(ctx, func() error {
		var innerErr error
		deleted, innerErr = r.Next.DeleteOlderThan(ctx, db, age)
		return innerErr
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"age":     age.String(),
		"deleted": deleted,
	}
	logkit.LogMw(ctx, fields, err)

	return deleted, err
}
