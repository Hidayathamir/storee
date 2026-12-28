package idempotencyusecase

import (
	"context"
	"errors"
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

// IsMarked forwards the delivery check through the usecase decorator.
func (u *IdempotencyUsecaseMwLogger) IsMarked(ctx context.Context, key, group string) (bool, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()
	reader, ok := u.Next.(interface {
		IsMarked(context.Context, string, string) (bool, error)
	})
	var marked bool
	var err error
	if ok {
		marked, err = reader.IsMarked(ctx, key, group)
	} else {
		err = errors.New("missing delivery marker reader")
	}
	telemetry.RecordError(span, err)
	logkit.LogMw(ctx, logrus.Fields{"consumer_group": group}, err)
	return marked, err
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

func (u *IdempotencyUsecaseMwLogger) RunDedupeTx(ctx context.Context, m Meta, fn func(ctx context.Context) error) (bool, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	duplicate, err := u.Next.RunDedupeTx(ctx, m, fn)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"idempotency_key": m.Key,
		"consumer_group":  m.ConsumerGroup,
		"topic":           m.Topic,
		"partition":       m.Partition,
		"record_offset":   m.Offset,
		"duplicate":       duplicate,
	}
	logkit.LogMw(ctx, fields, err)

	return duplicate, err
}
