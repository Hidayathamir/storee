package cache

import (
	"context"

	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/retrykit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ ChatPublisher = &ChatPublisherMwLogger{}

type ChatPublisherMwLogger struct {
	Next ChatPublisher
}

func NewChatPublisherMwLogger(next ChatPublisher) *ChatPublisherMwLogger {
	return &ChatPublisherMwLogger{Next: next}
}

func (p *ChatPublisherMwLogger) PublishChanged(ctx context.Context, userIDs []int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.CacheRetry(ctx, func() error {
		return p.Next.PublishChanged(ctx, userIDs)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"user_ids": userIDs,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}
