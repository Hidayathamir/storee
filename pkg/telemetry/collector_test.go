package telemetry_test

import (
	"context"
	"net"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/pkg/otelkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	collectorlogs "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	collectortrace "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	resourcepb "go.opentelemetry.io/proto/otlp/resource/v1"
	"google.golang.org/grpc"
)

type exported struct{ signal, service, namespace, name, trace string }

// collector receives real OTLP exports on a loopback port.
type collector struct {
	collectortrace.UnimplementedTraceServiceServer
	mu   sync.Mutex
	seen []exported
}

type logCollector struct {
	collectorlogs.UnimplementedLogsServiceServer
	*collector
}

func identity(resource *resourcepb.Resource) (service, namespace string) {
	for _, attribute := range resource.GetAttributes() {
		switch attribute.GetKey() {
		case "service.name":
			service = attribute.GetValue().GetStringValue()
		case "service.namespace":
			namespace = attribute.GetValue().GetStringValue()
		}
	}
	return service, namespace
}

func (c *collector) Export(_ context.Context, req *collectortrace.ExportTraceServiceRequest) (*collectortrace.ExportTraceServiceResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, group := range req.GetResourceSpans() {
		service, namespace := identity(group.GetResource())
		for _, scope := range group.GetScopeSpans() {
			for _, span := range scope.GetSpans() {
				c.seen = append(c.seen, exported{"span", service, namespace, span.GetName(), string(span.GetTraceId())})
			}
		}
	}
	return &collectortrace.ExportTraceServiceResponse{}, nil
}

func (l logCollector) Export(_ context.Context, req *collectorlogs.ExportLogsServiceRequest) (*collectorlogs.ExportLogsServiceResponse, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, group := range req.GetResourceLogs() {
		service, namespace := identity(group.GetResource())
		for _, scope := range group.GetScopeLogs() {
			for _, record := range scope.GetLogRecords() {
				l.seen = append(l.seen, exported{"log", service, namespace, record.GetBody().GetStringValue(), string(record.GetTraceId())})
			}
		}
	}
	return &collectorlogs.ExportLogsServiceResponse{}, nil
}

func (c *collector) find(signal, service, name string) (exported, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, item := range c.seen {
		if item.signal == signal && item.service == service && item.name == name {
			return item, true
		}
	}
	return exported{}, false
}

func serveCollector(t *testing.T, address string) *collector {
	t.Helper()
	listener, err := net.Listen("tcp", address)
	require.NoError(t, err)
	c, server := &collector{}, grpc.NewServer()
	collectortrace.RegisterTraceServiceServer(server, c)
	collectorlogs.RegisterLogsServiceServer(server, logCollector{collector: c})
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(server.Stop)
	return c
}

func freeAddress(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer func() { _ = listener.Close() }()
	return listener.Addr().String()
}

func asRole(t *testing.T, role string) {
	t.Helper()
	previous := os.Args[0]
	os.Args[0] = "/app/bin/" + role
	t.Cleanup(func() { os.Args[0] = previous })
}

func TestEachRoleHasItsOwnIdentity(t *testing.T) {
	address := freeAddress(t)
	received := serveCollector(t, address)
	cfg := config.NewConfig()
	cfg.Set(config.TelemetryOTLPEndpoint, address)
	app := cfg.GetAppName()
	require.NotEmpty(t, app)

	carrier := propagation.MapCarrier{}
	roles := []string{"webserver", "workerproducer", "workerconsumer", "workeridempotencycleaner", "workerorderexpiry"}
	for _, role := range roles {
		asRole(t, role)
		stopTraces, stopLogs := telemetry.InitTraceProvider(cfg), telemetry.InitLogProvider(cfg)
		otelkit.ValidateAbleToExportSpan()
		ctx := otel.GetTextMapPropagator().Extract(context.Background(), carrier)
		ctx, span := otel.Tracer("test").Start(ctx, "work")
		otel.GetTextMapPropagator().Inject(ctx, carrier)
		telemetry.EmitLogEntry(&logrus.Entry{Context: ctx, Level: logrus.InfoLevel, Message: "work"})
		span.End()
		require.Eventually(t, func() bool {
			_, ok := received.find("span", app+"-"+role, "startup-check-"+role)
			return ok
		}, 10*time.Second, 20*time.Millisecond, role)
		stopLogs()
		stopTraces()
	}
	first, ok := received.find("span", app+"-webserver", "work")
	require.True(t, ok)
	require.NotEmpty(t, first.trace)
	for _, role := range roles {
		for _, signal := range []string{"span", "log"} {
			item, ok := received.find(signal, app+"-"+role, "work")
			require.True(t, ok, "%s from %s", signal, role)
			require.Equal(t, app, item.namespace)
			require.Equal(t, first.trace, item.trace, "one trace must span every role")
		}
	}
}
