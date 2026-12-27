package telemetry

import (
	"context"
	"fmt"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploggrpc"
	"go.opentelemetry.io/otel/log"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.20.0"
)

var logger log.Logger = otel.GetLoggerProvider().Logger(instrumentationScope)

func InitLogProvider(cfg *config.Config) Stop {
	exporter := newLogExporter(cfg)

	lp := sdklog.NewLoggerProvider(
		sdklog.WithProcessor(sdklog.NewBatchProcessor(exporter)),
		sdklog.WithResource(
			resource.NewWithAttributes(
				semconv.SchemaURL,
				semconv.ServiceNameKey.String(telemetryServiceName(cfg)),
			),
		),
	)

	otel.SetLoggerProvider(lp)

	logger = lp.Logger(telemetryServiceName(cfg))

	stop := func() {
		err := lp.ForceFlush(context.Background())
		if err != nil {
			fmt.Println(errkit.AddFuncName(err, "telemetry.InitLogProvider"))
		}
		err = lp.Shutdown(context.Background())
		if err != nil {
			fmt.Println(errkit.AddFuncName(err, "telemetry.InitLogProvider"))
		}
	}

	return stop
}

func newLogExporter(cfg *config.Config) sdklog.Exporter {
	endpoint := cfg.GetTelemetryOTLPEndpoint()
	if endpoint == "" {
		err := fmt.Errorf("missing OTLP endpoint configuration")
		panic(err)
	}

	options := []otlploggrpc.Option{
		otlploggrpc.WithEndpoint(endpoint),
		otlploggrpc.WithInsecure(),
	}

	exporter, err := otlploggrpc.New(context.Background(), options...)
	if err != nil {
		panic(err)
	}

	return exporter
}
