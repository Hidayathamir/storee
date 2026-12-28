package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/inbound/http/middleware"
	"github.com/Hidayathamir/storee/internal/provider"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/gofiber/fiber/v2"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type memoryStorage struct {
	mu sync.Mutex
	m  map[string][]byte
}

func newMemoryStorage() *memoryStorage {
	return &memoryStorage{m: make(map[string][]byte)}
}

func (s *memoryStorage) Get(key string) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.m[key], nil
}

func (s *memoryStorage) Set(key string, val []byte, exp time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[key] = val
	return nil
}

func (s *memoryStorage) Delete(key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.m, key)
	return nil
}

func (s *memoryStorage) Reset() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m = make(map[string][]byte)
	return nil
}

func (s *memoryStorage) Close() error { return nil }

func newTestApp(handlers ...fiber.Handler) *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: func(ctx *fiber.Ctx, err error) error {
			return ctx.SendStatus(errkit.GetHTTPError(err).HTTPCode)
		},
	})
	for _, handler := range handlers {
		app.Use(handler)
	}
	app.Get("/", func(ctx *fiber.Ctx) error {
		return ctx.SendString("ok")
	})
	return app
}

func doRequest(t *testing.T, app *fiber.App, key string) int {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Test-Key", key)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	return resp.StatusCode
}

func TestNewRateLimitBlocksAfterMax(t *testing.T) {
	const max = 2
	keyGenerator := func(ctx *fiber.Ctx) string { return ctx.Get("X-Test-Key") }
	app := newTestApp(middleware.NewRateLimit(max, time.Minute, keyGenerator, newMemoryStorage()))

	for i := 0; i < max; i++ {
		assert.Equal(t, http.StatusOK, doRequest(t, app, "a"))
	}
	assert.Equal(t, http.StatusTooManyRequests, doRequest(t, app, "a"))
}

func TestNewRateLimitSeparatesKeys(t *testing.T) {
	keyGenerator := func(ctx *fiber.Ctx) string { return ctx.Get("X-Test-Key") }
	app := newTestApp(middleware.NewRateLimit(1, time.Minute, keyGenerator, newMemoryStorage()))

	assert.Equal(t, http.StatusOK, doRequest(t, app, "a"))
	assert.Equal(t, http.StatusTooManyRequests, doRequest(t, app, "a"))
	assert.Equal(t, http.StatusOK, doRequest(t, app, "b"))
}

func TestNewRateLimitGuestDisabledPassesThrough(t *testing.T) {
	v := viper.New()
	v.Set("ratelimit.enabled", false)
	cfg := &config.Config{Viper: v}

	app := newTestApp(middleware.NewRateLimitGuest(cfg, nil))

	for i := 0; i < 50; i++ {
		assert.Equal(t, http.StatusOK, doRequest(t, app, "a"))
	}
}

func TestLoginBackendUnavailable(t *testing.T) {
	cfg := config.NewConfig()
	cfg.SetRateLimitLoginMax(2)
	cfg.SetRateLimitLoginWindowSeconds(60)
	client := provider.NewRedisClient(cfg)
	require.NoError(t, client.Close())
	for _, enabled := range []bool{true, false} {
		cfg.SetRateLimitEnabled(enabled)
		before := middleware.LoginBackendFailures()
		app := newTestApp(middleware.NewRateLimitLogin(cfg, client))
		app.Post("/login", func(ctx *fiber.Ctx) error { return ctx.SendStatus(http.StatusOK) })
		for range 3 {
			res, err := app.Test(httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"username":"user"}`)))
			require.NoError(t, err)
			require.NoError(t, res.Body.Close())
			require.Equal(t, http.StatusServiceUnavailable, res.StatusCode)
		}
		require.Equal(t, before+3, middleware.LoginBackendFailures())
	}
}

func TestLoginBackendRedis(t *testing.T) {
	cfg := config.DisposableTestConfig(true)
	if cfg == nil {
		t.Skip("requires disposable stores")
	}
	cfg.SetRateLimitEnabled(true)
	cfg.SetRateLimitLoginMax(2)
	cfg.SetRateLimitLoginWindowSeconds(600)
	client := provider.NewRedisClient(cfg)
	defer client.Close()
	before := middleware.LoginBackendFailures()
	app := newTestApp(middleware.NewRateLimitLogin(cfg, client))
	app.Post("/login", func(ctx *fiber.Ctx) error { return ctx.SendStatus(http.StatusOK) })
	body := `{"username":"probe` + time.Now().Format("150405.000000000") + `"}`
	for _, code := range []int{http.StatusOK, http.StatusOK, http.StatusTooManyRequests} {
		res, err := app.Test(httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(body)))
		require.NoError(t, err)
		require.NoError(t, res.Body.Close())
		require.Equal(t, code, res.StatusCode)
	}
	require.Equal(t, before, middleware.LoginBackendFailures())
}

func TestNewRateLimitLoginBlocksAfterMaxForSameUsername(t *testing.T) {
	cfg := config.NewConfig()
	cfg.SetRateLimitEnabled(true)
	cfg.SetRateLimitLoginMax(2)
	cfg.SetRateLimitLoginWindowSeconds(60)

	app := newTestApp(middleware.NewRateLimitLogin(cfg, nil))
	app.Post("/login", func(ctx *fiber.Ctx) error { return ctx.SendStatus(fiber.StatusOK) })

	body := `{"username":"victim","password":"wrong-password!"}`

	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(fiber.MethodPost, "/login", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		res, err := app.Test(req)
		require.NoError(t, err)
		require.Equal(t, fiber.StatusOK, res.StatusCode)
	}

	req := httptest.NewRequest(fiber.MethodPost, "/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	res, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusTooManyRequests, res.StatusCode)
}

func TestNewRateLimitLoginDisabledPassesThrough(t *testing.T) {
	cfg := config.NewConfig()
	cfg.SetRateLimitEnabled(false)

	app := newTestApp(middleware.NewRateLimitLogin(cfg, nil))
	app.Post("/login", func(ctx *fiber.Ctx) error { return ctx.SendStatus(fiber.StatusOK) })

	req := httptest.NewRequest(fiber.MethodPost, "/login", strings.NewReader(`{"username":"a"}`))
	req.Header.Set("Content-Type", "application/json")
	res, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, res.StatusCode)
}

func TestRateLimitGuestCapsLoginAcrossUsernames(t *testing.T) {
	cfg := config.NewConfig()
	cfg.SetRateLimitEnabled(true)
	cfg.SetRateLimitGuestMax(2)
	cfg.SetRateLimitGuestWindowSeconds(60)
	cfg.SetRateLimitLoginMax(10)
	cfg.SetRateLimitLoginWindowSeconds(60)

	guestLimiter := middleware.NewRateLimit(
		cfg.GetRateLimitGuestMax(),
		time.Duration(cfg.GetRateLimitGuestWindowSeconds())*time.Second,
		func(ctx *fiber.Ctx) string { return "ratelimit:guest:" + ctx.IP() },
		newMemoryStorage(),
	)
	app := newTestApp(guestLimiter, middleware.NewRateLimitLogin(cfg, nil))
	app.Post("/login", func(ctx *fiber.Ctx) error { return ctx.SendStatus(fiber.StatusOK) })

	for i, username := range []string{"alice", "bob", "carol"} {
		body := `{"username":"` + username + `"}`
		req := httptest.NewRequest(fiber.MethodPost, "/login", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		res, err := app.Test(req)
		require.NoError(t, err)
		if i < 2 {
			require.Equal(t, fiber.StatusOK, res.StatusCode)
			continue
		}
		assert.Equal(t, fiber.StatusTooManyRequests, res.StatusCode)
	}
}
