package middleware_test

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/inbound/http/middleware"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCORS_PreflightSkipsAuthAndAllowsBrowserHeaders(t *testing.T) {
	cfg := config.NewConfig()
	cfg.SetWebCORSAllowedOrigins("*")
	app := fiber.New()
	// The reason auth sits behind CORS in this test is because a preflight must pass even without a token.
	auth := func(ctx *fiber.Ctx) error { return ctx.SendStatus(fiber.StatusUnauthorized) }
	app.Use(middleware.NewCORS(cfg))
	app.Get("/api/users/_current", auth)

	req := httptest.NewRequest(fiber.MethodOptions, "/api/users/_current", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	req.Header.Set("Access-Control-Request-Method", fiber.MethodGet)
	req.Header.Set("Access-Control-Request-Headers", "authorization,content-type")

	res, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusNoContent, res.StatusCode)
	assert.Equal(t, "*", res.Header.Get("Access-Control-Allow-Origin"))
	assert.Contains(t, strings.ToLower(res.Header.Get("Access-Control-Allow-Headers")), "authorization")
	assert.Contains(t, res.Header.Get("Access-Control-Expose-Headers"), "X-Trace-Id")
	assert.Contains(t, res.Header.Get("Access-Control-Expose-Headers"), "Retry-After")
}

func TestCORS_ActualRequestCarriesAllowOrigin(t *testing.T) {
	cfg := config.NewConfig()
	cfg.SetWebCORSAllowedOrigins("*")
	app := fiber.New()
	app.Use(middleware.NewCORS(cfg))
	app.Get("/api/users/_current", func(ctx *fiber.Ctx) error { return ctx.SendString("ok") })

	req := httptest.NewRequest(fiber.MethodGet, "/api/users/_current", nil)
	req.Header.Set("Origin", "http://localhost:5173")

	res, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, res.StatusCode)
	assert.Equal(t, "*", res.Header.Get("Access-Control-Allow-Origin"))
}
