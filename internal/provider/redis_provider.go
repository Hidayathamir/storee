package provider

import (
	"github.com/Hidayathamir/storee/internal/config"
	"github.com/redis/go-redis/v9"
)

func NewRedisClient(cfg *config.Config) *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:       cfg.GetRedisAddr(),
		Username:   cfg.GetRedisUsername(),
		Password:   cfg.GetRedisPassword(),
		DB:         cfg.GetRedisDB(),
		MaxRetries: 3,
		// The reason the deadline of the caller counts is because a hanging Redis would otherwise hold each request for seconds.
		ContextTimeoutEnabled: true,
	})
}
