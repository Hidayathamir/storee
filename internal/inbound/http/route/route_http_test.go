package route_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dependency_injection"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http/middleware"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/Hidayathamir/storee/internal/inbound/http/route"
	"github.com/Hidayathamir/storee/internal/inbound/websocket"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type rejectedSession struct{}

func (rejectedSession) Verify(context.Context, dto.VerifyUserRequest) (dto.UserAuth, error) {
	return dto.UserAuth{}, errors.New("private session detail")
}

func TestRouteErrorStatus(t *testing.T) {
	cfg := config.NewConfig()
	cfg.SetWebExposeErrorDetail(false)
	app := fiber.New(fiber.Config{ErrorHandler: response.NewErrorHandler(cfg)})
	next := func(ctx *fiber.Ctx) error { return ctx.Next() }
	handler := websocket.NewNotificationHandler(websocket.NewHub(), rejectedSession{}, nil)
	route.Setup(app, &dependency_injection.Controllers{NotificationHandler: handler}, &dependency_injection.Middlewares{
		RecoverMiddleware: recover.New(), AuthMiddleware: next, CORSMiddleware: next,
		TraceIDMiddleware: next, OtelFiberMiddleware: next, RateLimitGuestMiddleware: next, LoginRateLimitMiddleware: next,
	}, "", 0)
	app.Get("/failure", func(*fiber.Ctx) error { return errors.New("private driver detail") })
	for _, tc := range []struct {
		path    string
		upgrade bool
		status  int
	}{
		{"/api/ws/notifications", false, http.StatusUpgradeRequired},
		{"/api/ws/notifications?token=private", true, http.StatusUnauthorized},
		{"/unknown", false, http.StatusNotFound},
		{"/failure", false, http.StatusInternalServerError},
	} {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		if tc.upgrade {
			req.Header.Set("Connection", "Upgrade")
			req.Header.Set("Upgrade", "websocket")
		}
		res, err := app.Test(req)
		require.NoError(t, err)
		body, err := io.ReadAll(res.Body)
		require.NoError(t, err)
		require.NoError(t, res.Body.Close())
		require.Equal(t, tc.status, res.StatusCode, tc.path)
		require.NotContains(t, string(body), "private")
	}
}

func TestGuestRateLimitDoesNotApplyToAuthenticatedUsersRoute(t *testing.T) {
	passThrough := func(ctx *fiber.Ctx) error { return ctx.Next() }
	app := fiber.New(fiber.Config{
		ErrorHandler: func(ctx *fiber.Ctx, err error) error {
			return ctx.SendStatus(errkit.GetHTTPError(err).HTTPCode)
		},
	})

	middlewares := &dependency_injection.Middlewares{
		AuthMiddleware:           passThrough,
		CORSMiddleware:           passThrough,
		TraceIDMiddleware:        passThrough,
		OtelFiberMiddleware:      passThrough,
		RecoverMiddleware:        recover.New(),
		RateLimitGuestMiddleware: middleware.NewRateLimit(1, time.Minute, func(ctx *fiber.Ctx) string { return "guest" }, nil),
		LoginRateLimitMiddleware: passThrough,
	}
	route.Setup(app, &dependency_injection.Controllers{}, middlewares, "", 0)

	request := func(method, path string) int {
		t.Helper()
		res, err := app.Test(httptest.NewRequest(method, path, nil))
		require.NoError(t, err)
		return res.StatusCode
	}

	assert.NotEqual(t, fiber.StatusTooManyRequests, request(fiber.MethodGet, "/api/users/123"))
	assert.NotEqual(t, fiber.StatusTooManyRequests, request(fiber.MethodGet, "/api/users/123"))

	assert.NotEqual(t, fiber.StatusTooManyRequests, request(fiber.MethodPost, "/api/users"))
	assert.Equal(t, fiber.StatusTooManyRequests, request(fiber.MethodPost, "/api/users"))
}
