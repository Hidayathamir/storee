package messaging

import (
	"context"

	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/retrykit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ OutboxProducer = &OutboxProducerMwLogger{}

type OutboxProducerMwLogger struct {
	Next OutboxProducer
}

func NewOutboxProducerMwLogger(next OutboxProducer) *OutboxProducerMwLogger {
	return &OutboxProducerMwLogger{
		Next: next,
	}
}

func (p *OutboxProducerMwLogger) CleanupProduced(ctx context.Context) (int64, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	deleted, err := retrykit.MessagingRetryWithData(ctx, func() (int64, error) {
		return p.Next.CleanupProduced(ctx)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{"deleted": deleted}
	logkit.LogMw(ctx, fields, err)

	return deleted, err
}

func (p *OutboxProducerMwLogger) ProducePending(ctx context.Context) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.MessagingRetry(ctx, func() error {
		return p.Next.ProducePending(ctx)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{}
	logkit.LogMw(ctx, fields, err)

	return err
}
