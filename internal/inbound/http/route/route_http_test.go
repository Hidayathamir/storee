package route_test

import (
	"io"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dependency_injection"
	"github.com/Hidayathamir/storee/internal/inbound/http/middleware"
	"github.com/Hidayathamir/storee/internal/inbound/http/route"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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

func TestHealthRouteReturnsOk(t *testing.T) {
	passThrough := func(ctx *fiber.Ctx) error { return ctx.Next() }
	app := fiber.New()
	middlewares := &dependency_injection.Middlewares{
		AuthMiddleware:      passThrough,
		CORSMiddleware:      passThrough,
		TraceIDMiddleware:   passThrough,
		OtelFiberMiddleware: passThrough,
		RecoverMiddleware:   recover.New(),
	}
	route.Setup(app, &dependency_injection.Controllers{}, middlewares, "", 0)

	res, err := app.Test(httptest.NewRequest(fiber.MethodGet, "/health", nil))
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, res.StatusCode)
	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	assert.JSONEq(t, `{"status":"ok"}`, string(body))
}
