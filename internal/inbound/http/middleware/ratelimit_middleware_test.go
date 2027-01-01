package middleware_test

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/inbound/http/middleware"
	"github.com/Hidayathamir/storee/internal/provider"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/utils"
	"github.com/redis/go-redis/v9"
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

// TestNewRateLimitKeepsItsOwnKey covers the memory of a request, which Fiber uses again for the next one.
func TestNewRateLimitKeepsItsOwnKey(t *testing.T) {
	memory := []byte("a")
	storage := newMemoryStorage()
	keyGenerator := func(*fiber.Ctx) string { return utils.UnsafeString(memory) }
	app := newTestApp(middleware.NewRateLimit(1, time.Minute, keyGenerator, storage))

	assert.Equal(t, http.StatusOK, doRequest(t, app, ""))
	memory[0] = 'b'
	require.Len(t, storage.m, 1)
	for key := range storage.m {
		require.Equal(t, "a", key, "the next request must not change a stored key")
	}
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

// failingCommand makes one Redis command fail while the others still work.
type failingCommand struct {
	name string
	on   atomic.Bool
}

func (h *failingCommand) DialHook(next redis.DialHook) redis.DialHook { return next }
func (h *failingCommand) ProcessPipelineHook(next redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	return next
}
func (h *failingCommand) ProcessHook(next redis.ProcessHook) redis.ProcessHook {
	return func(ctx context.Context, cmd redis.Cmder) error {
		if h.on.Load() && cmd.Name() == h.name {
			err := errors.New("injected failure")
			cmd.SetErr(err)
			return err
		}
		return next(ctx, cmd)
	}
}

// redisLink forwards to the disposable Redis and can cut every connection.
type redisLink struct {
	mu    sync.Mutex
	down  bool
	conns []net.Conn
}

func (l *redisLink) serve(listener net.Listener, target string) {
	for {
		client, err := listener.Accept()
		if err != nil {
			return
		}
		server, err := net.Dial("tcp", target)
		l.mu.Lock()
		if err != nil || l.down {
			_ = client.Close()
			if err == nil {
				_ = server.Close()
			}
			l.mu.Unlock()
			continue
		}
		l.conns = append(l.conns, client, server)
		l.mu.Unlock()
		go func() { _, _ = io.Copy(server, client) }()
		go func() { _, _ = io.Copy(client, server) }()
	}
}

func (l *redisLink) set(down bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.down = down
	for _, conn := range l.conns {
		_ = conn.Close()
	}
	l.conns = nil
}

func TestLoginBackendRecoveryRedis(t *testing.T) {
	cfg := config.DisposableTestConfig(true)
	if cfg == nil {
		t.Skip("requires disposable stores")
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer func() { _ = listener.Close() }()
	link := &redisLink{}
	go link.serve(listener, cfg.GetRedisAddr())
	defer link.set(true)
	cfg.SetRedisPort(listener.Addr().(*net.TCPAddr).Port)
	cfg.SetRateLimitEnabled(true)
	cfg.SetRateLimitLoginMax(3)
	cfg.SetRateLimitLoginWindowSeconds(600)
	client := provider.NewRedisClient(cfg)
	defer func() { _ = client.Close() }()
	expiry := &failingCommand{name: "expire"}
	client.AddHook(expiry)
	app := newTestApp(middleware.NewRateLimitLogin(cfg, client))
	app.Post("/login", func(ctx *fiber.Ctx) error { return ctx.SendStatus(http.StatusOK) })
	body := `{"username":"recover` + time.Now().Format("150405.000000000") + `"}`
	login := func(want int) {
		t.Helper()
		res, err := app.Test(httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(body)), 10000)
		require.NoError(t, err)
		require.NoError(t, res.Body.Close())
		require.Equal(t, want, res.StatusCode)
	}
	before := middleware.LoginBackendFailures()
	login(http.StatusOK)

	link.set(true)
	login(http.StatusServiceUnavailable)
	link.set(false)
	login(http.StatusOK)

	expiry.on.Store(true)
	login(http.StatusServiceUnavailable)
	expiry.on.Store(false)
	require.Equal(t, before+2, middleware.LoginBackendFailures())
	// The reason the next attempt is refused is because the attempt without an expiry was still counted.
	login(http.StatusTooManyRequests)
	require.Equal(t, before+2, middleware.LoginBackendFailures())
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
