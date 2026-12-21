package route_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dependency_injection"
	"github.com/Hidayathamir/storee/internal/inbound/http/middleware"
	"github.com/Hidayathamir/storee/internal/inbound/http/route"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCORSPreflightThroughRealRouteSetup guards the wiring itself: CORS must sit
// before auth on the /api group, and a restricted allow-list must reject other origins.
func TestCORSPreflightThroughRealRouteSetup(t *testing.T) {
	cfg := config.NewConfig()
	cfg.SetWebCORSAllowedOrigins("http://localhost:5173")

	passThrough := func(ctx *fiber.Ctx) error { return ctx.Next() }
	rejectAuth := func(ctx *fiber.Ctx) error { return ctx.SendStatus(http.StatusUnauthorized) }

	app := fiber.New()
	route.Setup(app, &dependency_injection.Controllers{}, &dependency_injection.Middlewares{
		AuthMiddleware:           rejectAuth,
		CORSMiddleware:           middleware.NewCORS(cfg),
		TraceIDMiddleware:        passThrough,
		OtelFiberMiddleware:      passThrough,
		RecoverMiddleware:        recover.New(),
		RateLimitGuestMiddleware: passThrough,
		LoginRateLimitMiddleware: passThrough,
	}, "", 0)

	preflight := func(origin string) *http.Response {
		req := httptest.NewRequest(http.MethodOptions, "/api/users/_current", nil)
		req.Header.Set("Origin", origin)
		req.Header.Set("Access-Control-Request-Method", http.MethodGet)
		req.Header.Set("Access-Control-Request-Headers", "authorization,content-type")
		res, err := app.Test(req)
		require.NoError(t, err)
		return res
	}

	allowed := preflight("http://localhost:5173")
	assert.Equal(t, http.StatusNoContent, allowed.StatusCode)
	assert.Equal(t, "http://localhost:5173", allowed.Header.Get("Access-Control-Allow-Origin"))
	assert.True(t, strings.Contains(strings.ToLower(allowed.Header.Get("Access-Control-Allow-Headers")), "authorization"))

	denied := preflight("https://evil.example.com")
	assert.Empty(t, denied.Header.Get("Access-Control-Allow-Origin"))
}

// TestCORSPreflightOnImageProxy guards the presigned-upload path: the browser
// preflights a PUT with Content-Type before sending image bytes.
func TestCORSPreflightOnImageProxy(t *testing.T) {
	cfg := config.NewConfig()
	cfg.SetWebCORSAllowedOrigins("*")

	passThrough := func(ctx *fiber.Ctx) error { return ctx.Next() }

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer upstream.Close()

	app := fiber.New()
	route.Setup(app, &dependency_injection.Controllers{}, &dependency_injection.Middlewares{
		AuthMiddleware:           passThrough,
		CORSMiddleware:           middleware.NewCORS(cfg),
		TraceIDMiddleware:        passThrough,
		OtelFiberMiddleware:      passThrough,
		RecoverMiddleware:        recover.New(),
		RateLimitGuestMiddleware: passThrough,
		LoginRateLimitMiddleware: passThrough,
	}, upstream.URL, 1024*1024)

	req := httptest.NewRequest(http.MethodOptions, "/image/image/bob/photo.jpg", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	req.Header.Set("Access-Control-Request-Method", http.MethodPut)
	req.Header.Set("Access-Control-Request-Headers", "content-type")

	res, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNoContent, res.StatusCode)
	assert.Equal(t, "*", res.Header.Get("Access-Control-Allow-Origin"))
	assert.Contains(t, res.Header.Get("Access-Control-Allow-Methods"), "PUT")
}
