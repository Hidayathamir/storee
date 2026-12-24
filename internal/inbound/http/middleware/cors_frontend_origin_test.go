package middleware_test

import (
	"io"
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

func newCORSLoginApp(cfg *config.Config) *fiber.App {
	app := fiber.New()
	app.Use(middleware.NewCORS(cfg))
	app.Post("/api/users/_login", func(ctx *fiber.Ctx) error {
		ctx.Cookie(&fiber.Cookie{Name: "access_token", Value: "tok", Path: "/", MaxAge: 3600, HTTPOnly: true, SameSite: "Lax"})
		return ctx.Status(http.StatusOK).JSON(fiber.Map{"data": fiber.Map{"token": "tok"}})
	})
	return app
}

// The reason this asserts on wire headers is because browsers enforce CORS from them, not from server intent.
func TestCORS_DefaultConfig_EchoesFrontendOriginWithCredentials(t *testing.T) {
	cfg := config.NewConfig()
	app := newCORSLoginApp(cfg)

	req := httptest.NewRequest(http.MethodPost, "/api/users/_login", strings.NewReader(`{"username":"alice","password":"password1234"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://localhost:5173")

	res, err := app.Test(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode, string(body))
	assert.Equal(t, "http://localhost:5173", res.Header.Get("Access-Control-Allow-Origin"))
	assert.Equal(t, "true", res.Header.Get("Access-Control-Allow-Credentials"))
	assert.Contains(t, res.Header.Get("Vary"), "Origin")
	var cookie *http.Cookie
	for _, c := range res.Cookies() {
		if c.Name == "access_token" {
			cookie = c
		}
	}
	require.NotNil(t, cookie)
	assert.True(t, cookie.HttpOnly)
}

func TestCORS_DefaultConfig_PreflightEchoesFrontendOrigin(t *testing.T) {
	cfg := config.NewConfig()
	app := fiber.New()
	app.Use(middleware.NewCORS(cfg))
	app.Post("/api/users/_login", func(ctx *fiber.Ctx) error { return ctx.SendString("ok") })

	req := httptest.NewRequest(http.MethodOptions, "/api/users/_login", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	req.Header.Set("Access-Control-Request-Method", http.MethodPost)
	req.Header.Set("Access-Control-Request-Headers", "authorization,content-type")

	res, err := app.Test(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	assert.Equal(t, http.StatusNoContent, res.StatusCode)
	assert.Equal(t, "http://localhost:5173", res.Header.Get("Access-Control-Allow-Origin"))
	assert.Equal(t, "true", res.Header.Get("Access-Control-Allow-Credentials"))
	assert.Contains(t, res.Header.Get("Vary"), "Origin")
}

func TestCORS_DefaultConfig_RejectsUnknownOriginWithCredentials(t *testing.T) {
	cfg := config.NewConfig()
	app := newCORSLoginApp(cfg)

	req := httptest.NewRequest(http.MethodPost, "/api/users/_login", strings.NewReader(`{"username":"alice","password":"password1234"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://evil.example.com")

	res, err := app.Test(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	assert.NotEqual(t, "https://evil.example.com", res.Header.Get("Access-Control-Allow-Origin"))
	assert.NotEqual(t, "true", res.Header.Get("Access-Control-Allow-Credentials"))
	assert.Contains(t, res.Header.Get("Vary"), "Origin")
}
