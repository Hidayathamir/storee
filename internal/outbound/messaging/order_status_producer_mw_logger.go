package messaging

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/retrykit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

var _ OrderStatusProducer = &OrderStatusProducerMwLogger{}

type OrderStatusProducerMwLogger struct {
	Next OrderStatusProducer
}

func NewOrderStatusProducerMwLogger(next OrderStatusProducer) *OrderStatusProducerMwLogger {
	return &OrderStatusProducerMwLogger{
		Next: next,
	}
}

func (p *OrderStatusProducerMwLogger) SendOrderStatus(ctx context.Context, db *gorm.DB, event *dto.OrderStatusEvent) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.MessagingRetry(ctx, func() error {
		return p.Next.SendOrderStatus(ctx, db, event)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"event": event,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}
