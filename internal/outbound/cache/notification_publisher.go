package cache

import (
	"context"

	"github.com/redis/go-redis/v9"
)

//go:generate moq -out=../../mock/MockCacheNotificationPublisher.go -pkg=mock . NotificationPublisher

// NotificationPublisher tells every web server that a user has a new notification.
type NotificationPublisher interface {
	PublishCreated(ctx context.Context, userID int64) error
}

var _ NotificationPublisher = &NotificationPublisherImpl{}

type NotificationPublisherImpl struct {
	client *redis.Client
}

func NewNotificationPublisher(client *redis.Client) *NotificationPublisherImpl {
	return &NotificationPublisherImpl{client: client}
}
