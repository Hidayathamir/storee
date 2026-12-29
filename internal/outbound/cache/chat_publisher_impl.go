package cache

import (
	"context"

	"github.com/Hidayathamir/storee/pkg/constant/cachekey"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/redis/go-redis/v9"
)

func (p *ChatPublisherImpl) PublishChanged(ctx context.Context, userIDs []int64) error {
	_, err := p.client.Pipelined(ctx, func(pipe redis.Pipeliner) error {
		for _, userID := range userIDs {
			pipe.Publish(ctx, cachekey.ChatChanged, userID)
		}
		return nil
	})
	if err != nil {
		return errkit.AddFuncName(err, "cache.(*ChatPublisherImpl).PublishChanged")
	}
	return nil
}
