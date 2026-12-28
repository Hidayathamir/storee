package route_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Hidayathamir/storee/internal/dependency_injection"
	"github.com/Hidayathamir/storee/internal/inbound/http/route"
)

func TestImageProxyForwardsToInternalEndpoint(t *testing.T) {
	var gotPath, gotQuery, gotContentType string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		gotContentType = r.Header.Get(fiber.HeaderContentType)
		w.Header().Set(fiber.HeaderContentType, "image/jpeg")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("ok"))
	}))
	defer upstream.Close()

	passThrough := func(ctx *fiber.Ctx) error { return ctx.Next() }
	app := fiber.New()
	route.Setup(app, &dependency_injection.Controllers{}, &dependency_injection.Middlewares{
		AuthMiddleware:           passThrough,
		CORSMiddleware:           passThrough,
		TraceIDMiddleware:        passThrough,
		OtelFiberMiddleware:      passThrough,
		RecoverMiddleware:        recover.New(),
		RateLimitGuestMiddleware: passThrough,
		LoginRateLimitMiddleware: passThrough,
	}, upstream.URL, 1024*1024)

	req := httptest.NewRequest(http.MethodPut, "/image/image/bob/photo.jpg?X-Amz-Signature=abc", strings.NewReader("raw"))
	req.Header.Set(fiber.HeaderContentType, "image/jpeg")

	res, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, res.StatusCode)
	assert.Equal(t, "/image/bob/photo.jpg", gotPath)
	assert.Equal(t, "X-Amz-Signature=abc", gotQuery)
	assert.Equal(t, "image/jpeg", gotContentType)
}

func TestProxyMiddlewareRunsOncePerRequest(t *testing.T) {
	otelCount, traceCount := 0, 0
	counting := func(counter *int) fiber.Handler {
		return func(ctx *fiber.Ctx) error {
			*counter++
			return ctx.Next()
		}
	}
	passThrough := func(ctx *fiber.Ctx) error { return ctx.Next() }

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer upstream.Close()

	app := fiber.New()
	route.Setup(app, &dependency_injection.Controllers{}, &dependency_injection.Middlewares{
		AuthMiddleware:           passThrough,
		CORSMiddleware:           passThrough,
		TraceIDMiddleware:        counting(&traceCount),
		OtelFiberMiddleware:      counting(&otelCount),
		RecoverMiddleware:        recover.New(),
		RateLimitGuestMiddleware: passThrough,
		LoginRateLimitMiddleware: passThrough,
	}, upstream.URL, 1024*1024)

	otelCount, traceCount = 0, 0
	_, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/users/1", nil))
	require.NoError(t, err)
	assert.Equal(t, 1, otelCount, "api otel")
	assert.Equal(t, 1, traceCount, "api trace")

	otelCount, traceCount = 0, 0
	_, err = app.Test(httptest.NewRequest(http.MethodGet, "/image/image/bob/photo.jpg", nil))
	require.NoError(t, err)
	assert.Equal(t, 1, otelCount, "proxy otel")
	assert.Equal(t, 1, traceCount, "proxy trace")
}

func TestImageProxyEnforcesUploadCap(t *testing.T) {
	var calls int
	var condition string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		condition = r.Header.Get(fiber.HeaderIfNoneMatch)
	}))
	defer upstream.Close()

	passThrough := func(ctx *fiber.Ctx) error { return ctx.Next() }
	app := fiber.New()
	route.Setup(app, &dependency_injection.Controllers{}, &dependency_injection.Middlewares{
		AuthMiddleware:           passThrough,
		CORSMiddleware:           passThrough,
		TraceIDMiddleware:        passThrough,
		OtelFiberMiddleware:      passThrough,
		RecoverMiddleware:        recover.New(),
		RateLimitGuestMiddleware: passThrough,
		LoginRateLimitMiddleware: passThrough,
	}, upstream.URL, 4)

	for _, test := range []struct {
		body         string
		status, sent int
	}{
		{"12345", http.StatusRequestEntityTooLarge, 0},
		{"1234", http.StatusOK, 1},
	} {
		res, err := app.Test(httptest.NewRequest(http.MethodPut, "/image/image/users/7/photo.jpg", strings.NewReader(test.body)))
		require.NoError(t, err)
		require.Equal(t, test.status, res.StatusCode)
		require.Equal(t, test.sent, calls)
	}
	require.Equal(t, "*", condition)
}
