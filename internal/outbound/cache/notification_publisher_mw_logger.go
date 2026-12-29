package cache

import (
	"context"

	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/retrykit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ NotificationPublisher = &NotificationPublisherMwLogger{}

type NotificationPublisherMwLogger struct {
	Next NotificationPublisher
}

func NewNotificationPublisherMwLogger(next NotificationPublisher) *NotificationPublisherMwLogger {
	return &NotificationPublisherMwLogger{Next: next}
}

func (p *NotificationPublisherMwLogger) PublishCreated(ctx context.Context, userID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.CacheRetry(ctx, func() error {
		return p.Next.PublishCreated(ctx, userID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"user_id": userID,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}
