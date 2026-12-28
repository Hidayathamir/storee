package telemetry_test

import (
	"context"
	"net"
	"os"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/pkg/shutdown"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/log"
	"go.opentelemetry.io/otel/log/global"
)

func TestStalledCollectorDoesNotBlockShutdown(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = listener.Close() })
	go func() {
		for {
			_, err := listener.Accept()
			if err != nil {
				return
			}
		}
	}()
	cfg := config.NewConfig()
	cfg.Set(config.TelemetryOTLPEndpoint, listener.Addr().String())
	stopTraces := telemetry.InitTraceProvider(cfg)
	stopLogs := telemetry.InitLogProvider(cfg)
	_, span := telemetry.Start(context.Background())
	span.End()
	global.GetLoggerProvider().Logger("test").Emit(context.Background(), log.Record{})

	started := time.Now()
	stopLogs()
	stopTraces()
	require.Less(t, time.Since(started), 2*shutdown.Telemetry+time.Second)
}

func TestStopBudgetFitsGracePeriod(t *testing.T) {
	require.Less(t, shutdown.Drain+2*shutdown.Telemetry, shutdown.StopGrace)
	compose, err := os.ReadFile("../../docker-compose.yml")
	require.NoError(t, err)
	require.Contains(t, string(compose), "stop_grace_period: "+shutdown.StopGrace.String())
}
