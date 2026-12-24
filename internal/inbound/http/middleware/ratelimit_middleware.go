package middleware

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/redis/go-redis/v9"
)

// limiterRedisStorage adapts the shared redis client to limiter.Storage. Backend
// errors are swallowed so a redis outage degrades to "no limit" instead of
// rejecting every request.
type limiterRedisStorage struct {
	client *redis.Client
}

func (s *limiterRedisStorage) Get(key string) ([]byte, error) {
	b, err := s.client.Get(context.Background(), key).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	return b, nil
}

func (s *limiterRedisStorage) Set(key string, val []byte, exp time.Duration) error {
	_ = s.client.Set(context.Background(), key, val, exp).Err()
	return nil
}

func (s *limiterRedisStorage) Delete(key string) error {
	_ = s.client.Del(context.Background(), key).Err()
	return nil
}

func (s *limiterRedisStorage) Reset() error { return nil }

func (s *limiterRedisStorage) Close() error { return nil }

// NewRateLimitGuest limits unauthenticated requests per client IP. The counter
// lives in redis so the limit is shared by every webserver instance.
func NewRateLimitGuest(cfg *config.Config, redisClient *redis.Client) fiber.Handler {
	if !cfg.GetRateLimitEnabled() {
		return func(ctx *fiber.Ctx) error { return ctx.Next() }
	}
	return NewRateLimit(
		cfg.GetRateLimitGuestMax(),
		time.Duration(cfg.GetRateLimitGuestWindowSeconds())*time.Second,
		func(ctx *fiber.Ctx) string { return "ratelimit:guest:" + ctx.IP() },
		&limiterRedisStorage{client: redisClient},
	)
}

func parseRetryAfter(value string) int {
	n := 0
	for _, ch := range value {
		if ch < '0' || ch > '9' {
			return 0
		}
		n = n*10 + int(ch-'0')
	}
	return n
}

// NewRateLimit builds a limiter over an explicit storage backend so the
// behaviour can be exercised without redis.
func NewRateLimit(max int, expiration time.Duration, keyGenerator func(*fiber.Ctx) string, storage fiber.Storage) fiber.Handler {
	return limiter.New(limiter.Config{
		Max:          max,
		Expiration:   expiration,
		KeyGenerator: keyGenerator,
		Storage:      storage,
		LimitReached: func(ctx *fiber.Ctx) error {
			err := errkit.SetMessage(errkit.SetCode(fmt.Errorf("too many requests"), http.StatusTooManyRequests), "too many requests")
			// The reason the response header is read here is because the limiter stamps Retry-After on the response, not the request.
			if retryAfter := parseRetryAfter(ctx.GetRespHeader("Retry-After")); retryAfter > 0 {
				err = errkit.SetRetryAfter(err, retryAfter)
			}
			return errkit.AddFuncName(err, "middleware.NewRateLimit")
		},
	})
}

// NewRateLimitLogin throttles login attempts per (client IP, username) so
// password spraying from one host and brute force against one account are both
// covered. The body is read, not consumed — Fiber caches it for the handler.
func NewRateLimitLogin(cfg *config.Config, redisClient *redis.Client) fiber.Handler {
	if !cfg.GetRateLimitEnabled() {
		return func(ctx *fiber.Ctx) error { return ctx.Next() }
	}
	var storage fiber.Storage
	if redisClient != nil {
		storage = &limiterRedisStorage{client: redisClient}
	}
	return NewRateLimit(
		cfg.GetRateLimitLoginMax(),
		time.Duration(cfg.GetRateLimitLoginWindowSeconds())*time.Second,
		func(ctx *fiber.Ctx) string {
			username := ""
			var body struct {
				Username string `json:"username"`
			}
			if err := json.Unmarshal(ctx.Body(), &body); err == nil {
				username = strings.ToLower(strings.TrimSpace(body.Username))
			}
			return "ratelimit:login:" + ctx.IP() + ":" + username
		},
		storage,
	)
}
