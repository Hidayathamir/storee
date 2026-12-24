package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/inbound/http/middleware"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The reason wildcard origins must not carry credentials is because the browser would then send the auth cookie to any site.
func TestCORS_ExplicitOriginAllowsCredentials(t *testing.T) {
	cfg := config.NewConfig()
	cfg.SetWebCORSAllowedOrigins("http://localhost:5173")

	app := fiber.New()
	app.Use(middleware.NewCORS(cfg))
	app.Get("/api/users/_current", func(ctx *fiber.Ctx) error { return ctx.SendString("ok") })

	req := httptest.NewRequest(http.MethodGet, "/api/users/_current", nil)
	req.Header.Set("Origin", "http://localhost:5173")

	res, err := app.Test(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	assert.Equal(t, http.StatusOK, res.StatusCode)
	assert.Equal(t, "http://localhost:5173", res.Header.Get("Access-Control-Allow-Origin"))
	assert.Equal(t, "true", res.Header.Get("Access-Control-Allow-Credentials"))
}

// The reason mixed lists are tested both ways is because credential safety must not depend on origin order.
func TestCORS_MixedWildcardListNeverAllowsCredentials(t *testing.T) {
	for _, origins := range []string{"https://a.example.com,*", "*,https://a.example.com"} {
		cfg := config.NewConfig()
		cfg.SetWebCORSAllowedOrigins(origins)

		app := fiber.New()
		app.Use(middleware.NewCORS(cfg))
		app.Get("/api/users/_current", func(ctx *fiber.Ctx) error { return ctx.SendString("ok") })

		req := httptest.NewRequest(http.MethodGet, "/api/users/_current", nil)
		req.Header.Set("Origin", "https://a.example.com")

		res, err := app.Test(req)
		require.NoError(t, err)
		assert.NotEqual(t, "true", res.Header.Get("Access-Control-Allow-Credentials"), "origins=%s must not allow credentials", origins)
		_ = res.Body.Close()
	}
}

func TestCORS_WildcardNeverAllowsCredentials(t *testing.T) {
	cfg := config.NewConfig()
	cfg.SetWebCORSAllowedOrigins("*")

	app := fiber.New()
	app.Use(middleware.NewCORS(cfg))
	app.Get("/api/users/_current", func(ctx *fiber.Ctx) error { return ctx.SendString("ok") })

	req := httptest.NewRequest(http.MethodGet, "/api/users/_current", nil)
	req.Header.Set("Origin", "http://localhost:5173")

	res, err := app.Test(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	allowOrigin := res.Header.Get("Access-Control-Allow-Origin")
	allowCredentials := res.Header.Get("Access-Control-Allow-Credentials")
	assert.False(t, allowOrigin == "*" && allowCredentials == "true", "wildcard origin must never be combined with credentials")
	if allowCredentials == "true" {
		assert.NotEqual(t, "*", allowOrigin)
	}
}
