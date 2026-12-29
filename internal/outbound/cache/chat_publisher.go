package cache

import (
	"context"

	"github.com/redis/go-redis/v9"
)

//go:generate moq -out=../../mock/MockCacheChatPublisher.go -pkg=mock . ChatPublisher

// ChatPublisher tells every web server that the chats of some users changed.
type ChatPublisher interface {
	PublishChanged(ctx context.Context, userIDs []int64) error
}

var _ ChatPublisher = &ChatPublisherImpl{}

type ChatPublisherImpl struct {
	client *redis.Client
}

func NewChatPublisher(client *redis.Client) *ChatPublisherImpl {
	return &ChatPublisherImpl{client: client}
}
