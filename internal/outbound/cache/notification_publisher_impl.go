package cache

import (
	"context"

	"github.com/Hidayathamir/storee/pkg/constant/cachekey"
	"github.com/Hidayathamir/storee/pkg/errkit"
)

func (p *NotificationPublisherImpl) PublishCreated(ctx context.Context, userID int64) error {
	if err := p.client.Publish(ctx, cachekey.NotificationCreated, userID).Err(); err != nil {
		return errkit.AddFuncName(err, "cache.(*NotificationPublisherImpl).PublishCreated")
	}
	return nil
}
