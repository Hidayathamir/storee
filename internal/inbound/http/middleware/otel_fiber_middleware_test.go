package middleware_test

import (
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/Hidayathamir/storee/internal/inbound/http/middleware"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestOtelFiberExportsNoQuerySecrets(t *testing.T) {
	exporter := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(append(telemetry.TraceProcessors(), sdktrace.WithSyncer(exporter))...)
	previous := otel.GetTracerProvider()
	otel.SetTracerProvider(provider)
	t.Cleanup(func() { otel.SetTracerProvider(previous) })

	app := fiber.New()
	app.Use(middleware.NewOtelFiberMiddleware())
	app.Get("/*", func(ctx *fiber.Ctx) error { return ctx.SendStatus(fiber.StatusOK) })
	for _, target := range []string{
		"/image/image/users/7/a.jpg?X-Amz-Signature=canary",
		"/api/ws/notifications?token=canary",
		"/api/users/_verify_email?token=canary",
	} {
		exporter.Reset()
		_, err := app.Test(httptest.NewRequest(fiber.MethodGet, target, nil))
		require.NoError(t, err)
		spans := exporter.GetSpans()
		require.Len(t, spans, 1)
		require.NotContains(t, fmt.Sprintf("%+v", spans), "canary")
		require.Contains(t, fmt.Sprint(spans[0].Attributes), "REDACTED", "the path must stay visible")
	}
}
