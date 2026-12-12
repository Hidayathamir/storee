package telemetry

import (
	"context"

	"github.com/Hidayathamir/storee/pkg/caller"
	"github.com/gofiber/fiber/v2"
	"github.com/twmb/franz-go/pkg/kgo"
	"go.opentelemetry.io/otel/trace"
)

func StartController(ctx *fiber.Ctx) trace.Span {
	newctx, span := tracer.Start(ctx.UserContext(), caller.FuncName(caller.WithSkip(1)))
	ctx.SetUserContext(newctx)
	return span
}

func StartConsumer(ctx context.Context, record *kgo.Record, skips ...int) (context.Context, trace.Span) {
	remoteSpanCtx := trace.SpanContextFromContext(record.Context)
	if remoteSpanCtx.IsValid() {
		ctx = trace.ContextWithRemoteSpanContext(ctx, remoteSpanCtx)
	}

	skip := 1
	if len(skips) > 0 {
		skip += skips[0]
	}

	return tracer.Start(ctx, caller.FuncName(caller.WithSkip(skip)))
}

func StartConsumerBatch(originalCtx context.Context, records []*kgo.Record) (context.Context, trace.Span) {
	var links []trace.Link
	for _, record := range records {
		remoteSpanCtx := trace.SpanContextFromContext(record.Context)
		if remoteSpanCtx.IsValid() {
			links = append(links, trace.Link{SpanContext: remoteSpanCtx})
		}
	}

	ctx, span := tracer.Start(originalCtx, caller.FuncName(caller.WithSkip(1)), trace.WithLinks(links...))

	for _, record := range records {
		_, innerSpan := StartConsumer(originalCtx, record, 1)

		spanCtx := span.SpanContext()
		if spanCtx.IsValid() {
			innerSpan.AddLink(trace.Link{SpanContext: spanCtx})
		}
		innerSpan.End()
	}

	return ctx, span
}

func Start(ctx context.Context) (context.Context, trace.Span) {
	return tracer.Start(ctx, caller.FuncName(caller.WithSkip(1)))
}
