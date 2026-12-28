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

var _ ProductChangedProducer = &ProductChangedProducerMwLogger{}

type ProductChangedProducerMwLogger struct {
	Next ProductChangedProducer
}

func NewProductChangedProducerMwLogger(next ProductChangedProducer) *ProductChangedProducerMwLogger {
	return &ProductChangedProducerMwLogger{
		Next: next,
	}
}

func (p *ProductChangedProducerMwLogger) SendProductChanged(ctx context.Context, db *gorm.DB, event *dto.ProductChangedEvent) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.MessagingRetry(ctx, func() error {
		return p.Next.SendProductChanged(ctx, db, event)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"event": event,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}
