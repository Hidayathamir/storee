package telemetry_test

import (
	"context"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/pkg/otelkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/sdk/trace"
)

func TestExportRecoversWithoutRestart(t *testing.T) {
	address := freeAddress(t)
	cfg := config.NewConfig()
	cfg.Set(config.TelemetryOTLPEndpoint, address)
	asRole(t, "webserver")
	started := time.Now()
	stopTraces, stopLogs := telemetry.InitTraceProvider(cfg), telemetry.InitLogProvider(cfg)
	t.Cleanup(func() { stopLogs(); stopTraces() })
	otelkit.ValidateAbleToExportSpan()
	require.Less(t, time.Since(started), time.Second, "startup must not wait for the collector")
	_, lost := otel.Tracer("test").Start(context.Background(), "during outage")
	lost.End()
	telemetry.EmitLogEntry(&logrus.Entry{Context: context.Background(), Level: logrus.InfoLevel, Message: "during outage"})
	provider, ok := otel.GetTracerProvider().(*trace.TracerProvider)
	require.True(t, ok)
	outage, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	require.Error(t, provider.ForceFlush(outage), "the export must fail before it can recover")

	received := serveCollector(t, address)
	service := cfg.GetAppName() + "-webserver"
	require.Eventually(t, func() bool {
		// The reason every check sends again is because a flush that ran out of time during the outage can still throw away the first span after it.
		_, span := otel.Tracer("test").Start(context.Background(), "after outage")
		span.End()
		telemetry.EmitLogEntry(&logrus.Entry{Context: context.Background(), Level: logrus.InfoLevel, Message: "after outage"})
		_, spanOK := received.find("span", service, "after outage")
		_, logOK := received.find("log", service, "after outage")
		return spanOK && logOK
	}, 2*time.Minute, 500*time.Millisecond, "a new connection can wait for a full retry delay")
}
