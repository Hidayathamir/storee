package provider_test

import (
	"io"
	"net/http/httptest"
	"testing"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/provider"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
)

// TestNewFiber_ClientAddress uses the test connection, which comes from 0.0.0.0.
func TestNewFiber_ClientAddress(t *testing.T) {
	for name, tc := range map[string]struct{ proxies, want string }{
		"no proxy":        {"", "0.0.0.0"},
		"other proxy":     {"10.0.0.1", "0.0.0.0"},
		"trusted address": {"10.0.0.1, 0.0.0.0", "203.0.113.7"},
		"trusted range":   {"0.0.0.0/8", "203.0.113.7"},
	} {
		t.Run(name, func(t *testing.T) {
			cfg := config.NewConfig()
			cfg.SetWebTrustedProxies(tc.proxies)
			app := provider.NewFiber(cfg)
			app.Get("/", func(ctx *fiber.Ctx) error { return ctx.SendString(ctx.IP()) })
			req := httptest.NewRequest("GET", "/", nil)
			req.Header.Set("X-Real-IP", "203.0.113.7")
			res, err := app.Test(req)
			require.NoError(t, err)
			body, err := io.ReadAll(res.Body)
			require.NoError(t, err)
			require.NoError(t, res.Body.Close())
			require.Equal(t, tc.want, string(body))
		})
	}
}
