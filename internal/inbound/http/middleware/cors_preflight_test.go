package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/inbound/http/middleware"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The reason preflight is asserted without credentials is because browsers send it before any auth and it must never 401.
func TestCORS_Preflight127OriginWorksWithoutAuth(t *testing.T) {
	cfg := config.NewConfig()

	app := fiber.New()
	app.Use(middleware.NewCORS(cfg))
	auth := func(ctx *fiber.Ctx) error { return ctx.SendStatus(http.StatusUnauthorized) }
	app.Post("/api/users", auth)

	req := httptest.NewRequest(http.MethodOptions, "/api/users", nil)
	req.Header.Set("Origin", "http://127.0.0.1:5173")
	req.Header.Set("Access-Control-Request-Method", http.MethodPost)
	req.Header.Set("Access-Control-Request-Headers", "accept,content-type")

	res, err := app.Test(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	assert.Equal(t, http.StatusNoContent, res.StatusCode)
	assert.Equal(t, "http://127.0.0.1:5173", res.Header.Get("Access-Control-Allow-Origin"))
	assert.Equal(t, "true", res.Header.Get("Access-Control-Allow-Credentials"))
	assert.Contains(t, strings.ToUpper(res.Header.Get("Access-Control-Allow-Methods")), "OPTIONS")
	assert.Contains(t, strings.ToLower(res.Header.Get("Access-Control-Allow-Headers")), "content-type")
	assert.Contains(t, strings.ToLower(res.Header.Get("Access-Control-Allow-Headers")), "authorization")
	assert.Contains(t, res.Header.Get("Vary"), "Origin")
}

func TestCORS_PreflightLocalhostStillWorksWithoutAuth(t *testing.T) {
	cfg := config.NewConfig()

	app := fiber.New()
	app.Use(middleware.NewCORS(cfg))
	auth := func(ctx *fiber.Ctx) error { return ctx.SendStatus(http.StatusUnauthorized) }
	app.Post("/api/users", auth)

	req := httptest.NewRequest(http.MethodOptions, "/api/users", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	req.Header.Set("Access-Control-Request-Method", http.MethodPost)
	req.Header.Set("Access-Control-Request-Headers", "accept,content-type")

	res, err := app.Test(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	assert.Equal(t, http.StatusNoContent, res.StatusCode)
	assert.Equal(t, "http://localhost:5173", res.Header.Get("Access-Control-Allow-Origin"))
	assert.Equal(t, "true", res.Header.Get("Access-Control-Allow-Credentials"))
}
