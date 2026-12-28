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
	time.Sleep(2 * time.Second)

	received := serveCollector(t, address)
	_, span := otel.Tracer("test").Start(context.Background(), "after outage")
	span.End()
	telemetry.EmitLogEntry(&logrus.Entry{Context: context.Background(), Level: logrus.InfoLevel, Message: "after outage"})
	service := cfg.GetAppName() + "-webserver"
	require.Eventually(t, func() bool {
		_, spanOK := received.find("span", service, "after outage")
		_, logOK := received.find("log", service, "after outage")
		return spanOK && logOK
	}, 40*time.Second, 50*time.Millisecond)
}
