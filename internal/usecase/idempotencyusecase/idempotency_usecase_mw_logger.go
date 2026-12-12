package idempotencyusecase

import (
	"context"
	"time"

	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ IdempotencyUsecase = &IdempotencyUsecaseMwLogger{}

type IdempotencyUsecaseMwLogger struct {
	Next IdempotencyUsecase
}

func NewIdempotencyUsecaseMwLogger(next IdempotencyUsecase) *IdempotencyUsecaseMwLogger {
	return &IdempotencyUsecaseMwLogger{
		Next: next,
	}
}

func (u *IdempotencyUsecaseMwLogger) InsertIfNotExists(ctx context.Context, key, consumerGroup, topic string, partition int32, offset int64) (bool, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	isNew, err := u.Next.InsertIfNotExists(ctx, key, consumerGroup, topic, partition, offset)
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

// Delete removes the de-dup row for one key so a redelivered record whose
// handler failed can run again instead of being skipped as a duplicate.
func (u *IdempotencyUsecaseMwLogger) Delete(ctx context.Context, key, consumerGroup string) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.Delete(ctx, key, consumerGroup)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"idempotency_key": key,
		"consumer_group":  consumerGroup,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (u *IdempotencyUsecaseMwLogger) DeleteOlderThan(ctx context.Context, age time.Duration) (int64, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	deleted, err := u.Next.DeleteOlderThan(ctx, age)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"age":     age.String(),
		"deleted": deleted,
	}
	logkit.LogMw(ctx, fields, err)

	return deleted, err
}
