package middleware_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/inbound/http/middleware"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newRateLimitEnvelopeApp() *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: response.NewErrorHandler(config.NewConfig()),
	})
	app.Use(middleware.NewRateLimit(2, time.Minute, func(ctx *fiber.Ctx) string { return "k" }, newMemoryStorage()))
	app.Get("/", func(ctx *fiber.Ctx) error { return ctx.SendString("ok") })
	return app
}

// The reason this test goes through the envelope error handler is because a 429 the client cannot read is the same failure as a 500 here.
func TestRateLimit_ExceededReturns429EnvelopeAndRetryAfter(t *testing.T) {
	app := newRateLimitEnvelopeApp()

	for i := 0; i < 2; i++ {
		res, err := app.Test(httptest.NewRequest(http.MethodGet, "/", nil))
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, res.StatusCode)
		_ = res.Body.Close()
	}

	res, err := app.Test(httptest.NewRequest(http.MethodGet, "/", nil))
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	assert.Equal(t, http.StatusTooManyRequests, res.StatusCode, string(body))
	// The reason the exact window is asserted is because a fallback constant would pass a non-empty check while lying to clients.
	requireWait(t, 60, res.Header.Get("Retry-After"))
	assert.Contains(t, string(body), `"error_message":"too many requests"`)
	assert.Contains(t, string(body), `"error_detail":""`)
	assert.NotContains(t, string(body), "NewRateLimit")
	assert.NotContains(t, string(body), "internal server error")
}

func TestRateLimitLogin_ExceededReturns429WithRetryAfter(t *testing.T) {
	cfg := config.NewConfig()
	cfg.SetRateLimitEnabled(true)
	cfg.SetRateLimitLoginMax(1)
	cfg.SetRateLimitLoginWindowSeconds(60)

	app := fiber.New(fiber.Config{
		ErrorHandler: response.NewErrorHandler(cfg),
	})
	app.Post("/login", middleware.NewRateLimitLogin(cfg, nil), func(ctx *fiber.Ctx) error {
		return ctx.SendString("ok")
	})

	res, err := app.Test(httptest.NewRequest(http.MethodPost, "/login", nil))
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)
	_ = res.Body.Close()

	res, err = app.Test(httptest.NewRequest(http.MethodPost, "/login", nil))
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	assert.Equal(t, http.StatusTooManyRequests, res.StatusCode, string(body))
	assert.NotEmpty(t, res.Header.Get("Retry-After"))
	assert.Contains(t, string(body), `"error_message":"too many requests"`)
	assert.NotContains(t, string(body), "internal server error")
}

// requireWait allows a few seconds less than the window, because the clock of the limiter goes on between two requests.
func requireWait(t *testing.T, window int, header string) {
	t.Helper()
	wait, err := strconv.Atoi(header)
	require.NoError(t, err)
	require.LessOrEqual(t, wait, window)
	require.Greater(t, wait, window-10)
}
