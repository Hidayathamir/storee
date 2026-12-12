package cache

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/redis/go-redis/v9"
)

//go:generate moq -out=../../mock/MockCacheUser.go -pkg=mock . UserCache

type UserCache interface {
	Get(ctx context.Context, id int64) (*dto.UserAuth, error)
	Set(ctx context.Context, userAuth *dto.UserAuth) error
	Delete(ctx context.Context, id int64) error
}

var _ UserCache = &UserCacheImpl{}

type UserCacheImpl struct {
	client *redis.Client
}

func NewUserCache(client *redis.Client) UserCache {
	return &UserCacheImpl{
		client: client,
	}
}
