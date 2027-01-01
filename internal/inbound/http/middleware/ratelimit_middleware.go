package middleware

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
)

type limiterRedisStorage struct {
	client   *redis.Client
	failOpen bool
}

func (s *limiterRedisStorage) Get(key string) ([]byte, error) {
	b, err := s.client.Get(context.Background(), key).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	if err != nil {
		s.signalFailure(err)
		if s.failOpen {
			return nil, nil
		}
		return nil, err
	}
	return b, nil
}

func (s *limiterRedisStorage) Set(key string, val []byte, exp time.Duration) error {
	if err := s.client.Set(context.Background(), key, val, exp).Err(); err != nil {
		s.signalFailure(err)
		if s.failOpen {
			return nil
		}
		return err
	}
	return nil
}

func (s *limiterRedisStorage) Delete(key string) error {
	if err := s.client.Del(context.Background(), key).Err(); err != nil {
		s.signalFailure(err)
		if s.failOpen {
			return nil
		}
		return err
	}
	return nil
}

func (s *limiterRedisStorage) signalFailure(err error) {
	logkit.Logger.WithError(err).Warn("rate limit backend unavailable")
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
		&limiterRedisStorage{client: redisClient, failOpen: true},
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
		Max:        max,
		Expiration: expiration,
		// The reason the key is copied is because Fiber uses the memory of a request again, and a stored key would then change to the key of another client.
		KeyGenerator: func(ctx *fiber.Ctx) string { return strings.Clone(keyGenerator(ctx)) },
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

var loginBackendFailures atomic.Uint64

// LoginBackendFailures returns the number of logins denied due to backend errors since startup.
func LoginBackendFailures() uint64 {
	return loginBackendFailures.Load()
}

func denyUnavailableLogin() error {
	count := loginBackendFailures.Add(1)
	logkit.Logger.WithField("fields", logrus.Fields{"count": count}).Warn("login backend unavailable; denying login")
	return errkit.SetCode(errors.New("login temporarily unavailable"), http.StatusServiceUnavailable)
}

// NewRateLimitLogin throttles login attempts per (client IP, username) so
// password spraying from one host and brute force against one account are both
// covered. The body is read, not consumed — Fiber caches it for the handler.
func NewRateLimitLogin(cfg *config.Config, redisClient *redis.Client) fiber.Handler {
	if !cfg.GetRateLimitEnabled() {
		return func(ctx *fiber.Ctx) error {
			if redisClient != nil {
				_, err := redisClient.Get(ctx.UserContext(), "ratelimit:login:health").Result()
				if err != nil && !errors.Is(err, redis.Nil) {
					return errkit.AddFuncName(denyUnavailableLogin(), "middleware.NewRateLimitLogin")
				}
			}
			return ctx.Next()
		}
	}
	if redisClient != nil {
		return newLoginRedisRateLimit(cfg, redisClient)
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
		nil,
	)
}

func newLoginRedisRateLimit(cfg *config.Config, redisClient *redis.Client) fiber.Handler {
	max := cfg.GetRateLimitLoginMax()
	window := time.Duration(cfg.GetRateLimitLoginWindowSeconds()) * time.Second
	return func(ctx *fiber.Ctx) error {
		username := ""
		var body struct {
			Username string `json:"username"`
		}
		if err := json.Unmarshal(ctx.Body(), &body); err == nil {
			username = strings.ToLower(strings.TrimSpace(body.Username))
		}
		if window <= 0 {
			return errkit.AddFuncName(errkit.SetCode(errors.New("invalid login window"), http.StatusServiceUnavailable), "middleware.newLoginRedisRateLimit")
		}
		// The reason the key includes the window is because failed expiry must never block a later window.
		key := fmt.Sprintf("ratelimit:login:%d:%s:%s", time.Now().UnixNano()/int64(window), ctx.IP(), username)
		count, err := redisClient.Incr(ctx.UserContext(), key).Result()
		if err != nil {
			return errkit.AddFuncName(denyUnavailableLogin(), "middleware.newLoginRedisRateLimit")
		}
		if err := redisClient.Expire(ctx.UserContext(), key, window).Err(); err != nil {
			return errkit.AddFuncName(denyUnavailableLogin(), "middleware.newLoginRedisRateLimit")
		}
		if count > int64(max) {
			const message = "too many login attempts, try again later"
			err := errkit.SetMessage(errkit.SetCode(errors.New(message), http.StatusTooManyRequests), message)
			left := int64(window) - time.Now().UnixNano()%int64(window)
			return errkit.AddFuncName(errkit.SetRetryAfter(err, int(left/int64(time.Second))+1), "middleware.newLoginRedisRateLimit")
		}
		return ctx.Next()
	}
}
