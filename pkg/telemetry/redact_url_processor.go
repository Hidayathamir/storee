package telemetry

import (
	"context"
	"strings"

	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

var urlAttributes = map[attribute.Key]bool{
	"http.target": true,
	"http.url":    true,
	"url.full":    true,
	"url.query":   true,
}

// RedactURLProcessor removes query strings from the URL attributes that a span
// starts with. Queries carry session tokens, verification tokens and signed
// storage access, which must not reach the trace backend.
type RedactURLProcessor struct{}

func (RedactURLProcessor) OnStart(_ context.Context, span sdktrace.ReadWriteSpan) {
	for _, attr := range span.Attributes() {
		if !urlAttributes[attr.Key] {
			continue
		}
		if attr.Key == "url.query" {
			span.SetAttributes(attr.Key.String("REDACTED"))
			continue
		}
		if path, _, found := strings.Cut(attr.Value.AsString(), "?"); found {
			span.SetAttributes(attr.Key.String(path + "?REDACTED"))
		}
	}
}

func (RedactURLProcessor) OnEnd(sdktrace.ReadOnlySpan) {}

func (RedactURLProcessor) Shutdown(context.Context) error { return nil }

func (RedactURLProcessor) ForceFlush(context.Context) error { return nil }
