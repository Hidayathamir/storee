package telemetry

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.20.0"
	"go.opentelemetry.io/otel/trace"
)

var tracer trace.Tracer = otel.Tracer(instrumentationScope)

func telemetryServiceName(cfg *config.Config) string {
	role := filepath.Base(os.Args[0])
	if role == "" || role == "." || role == "/" {
		role = "app"
	}
	return cfg.GetAppName() + "-" + role
}

func InitTraceProvider(cfg *config.Config) Stop {
	exporter := newSpanExporter(cfg)

	tp := sdktrace.NewTracerProvider(append(TraceProcessors(),
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(
			resource.NewWithAttributes(
				semconv.SchemaURL,
				semconv.ServiceNameKey.String(telemetryServiceName(cfg)),
			),
		),
	)...)

	otel.SetTracerProvider(tp)

	tracer = tp.Tracer(telemetryServiceName(cfg))

	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}))

	stop := func() {
		err := tp.ForceFlush(context.Background())
		if err != nil {
			fmt.Println(errkit.AddFuncName(err, "telemetry.InitTraceProvider"))
		}
		err = tp.Shutdown(context.Background())
		if err != nil {
			fmt.Println(errkit.AddFuncName(err, "telemetry.InitTraceProvider"))
		}
	}

	return stop
}

// TraceProcessors returns the processors that clean every span before export.
func TraceProcessors() []sdktrace.TracerProviderOption {
	return []sdktrace.TracerProviderOption{sdktrace.WithSpanProcessor(RedactURLProcessor{})}
}

func newSpanExporter(cfg *config.Config) sdktrace.SpanExporter {
	endpoint := cfg.GetTelemetryOTLPEndpoint()
	if endpoint == "" {
		err := fmt.Errorf("missing OTLP endpoint configuration")
		panic(err)
	}

	options := []otlptracegrpc.Option{
		otlptracegrpc.WithEndpoint(endpoint),
		otlptracegrpc.WithInsecure(),
	}

	exporter, err := otlptracegrpc.New(context.Background(), options...)
	if err != nil {
		panic(err)
	}

	return exporter
}
