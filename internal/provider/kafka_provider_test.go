package provider_test

import (
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/provider"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/twmb/franz-go/pkg/kgo"
)

func TestInvalidKafkaReset(t *testing.T) {
	cfg := config.NewConfig()
	cfg.Set(config.KafkaAutoOffsetReset, "invalid")
	require.Panics(t, func() { cfg.GetKafkaAutoOffsetReset() })
}

func TestDisposableKafkaReset(t *testing.T) {
	cfg := config.DisposableTestConfig(true)
	if cfg == nil {
		t.Skip("requires the disposable broker")
	}
	port, err := exec.Command("docker", "compose", "-p", cfg.GetDatabaseName(),
		"-f", "../../docker-compose.yml", "-f", "../../docker-compose.e2e.yml", "port", "kafka", "9093").Output()
	require.NoError(t, err)
	require.Equal(t, "127.0.0.1:39093", strings.TrimSpace(string(port)))
	cfg.Set(config.KafkaBootstrapServers, "127.0.0.1:39093")
	producer := provider.NewKafkaClientProducer(cfg)
	defer producer.Close()
	for _, kind := range []string{"single", "batch"} {
		for _, reset := range []string{"earliest", "latest"} {
			t.Run(kind+"/"+reset, func(t *testing.T) {
				name := "reset-" + uuid.NewString()
				ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
				defer cancel()
				send := func(value string) {
					record := &kgo.Record{Topic: name, Value: []byte(value)}
					require.NoError(t, producer.ProduceSync(ctx, record).FirstErr())
				}
				send("backlog")
				cfg.Set(config.KafkaAutoOffsetReset, reset)
				var consumer *kgo.Client
				if kind == "batch" {
					consumer = provider.NewKafkaClientConsumerBatch(cfg, name, name)
				} else {
					consumer = provider.NewKafkaClientConsumerSingle(cfg, name, name)
				}
				defer consumer.Close()
				expected := "backlog"
				if reset == "latest" {
					wait, stop := context.WithTimeout(ctx, 10*time.Second)
					records := consumer.PollRecords(wait, 1).Records()
					stop()
					require.Empty(t, records)
					expected = "new"
					send(expected)
				}
				fetch := consumer.PollRecords(ctx, 1)
				require.Empty(t, fetch.Errors())
				records := fetch.Records()
				require.Len(t, records, 1)
				require.Equal(t, expected, string(records[0].Value))
			})
		}
	}
}
