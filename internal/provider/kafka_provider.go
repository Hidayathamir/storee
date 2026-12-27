package provider

import (
	"strings"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/twmb/franz-go/plugin/kotel"
)

func NewKafkaClientProducer(cfg *config.Config) *kgo.Client {
	brokers := strings.Split(cfg.GetKafkaBootstrapServers(), ",")
	opts := []kgo.Opt{
		kgo.SeedBrokers(brokers...),
		kgo.AllowAutoTopicCreation(),
		kgo.RequestRetries(20),
	}

	tracer := kotel.NewTracer()
	opts = append(opts, kgo.WithHooks(tracer))

	client, err := kgo.NewClient(opts...)
	errkit.PanicIfErr(err)

	return client
}

func consumerResetOffset(cfg *config.Config) kgo.Offset {
	if cfg.GetKafkaAutoOffsetReset() == "latest" {
		return kgo.NewOffset().AtEnd()
	}
	return kgo.NewOffset().AtStart()
}

func NewKafkaClientConsumerBatch(cfg *config.Config, consumerGroup string, topic string) *kgo.Client {
	brokers := strings.Split(cfg.GetKafkaBootstrapServers(), ",")
	const _1MB = 1024 * 1024
	opts := []kgo.Opt{
		kgo.SeedBrokers(brokers...),
		kgo.ConsumerGroup(consumerGroup),
		kgo.ConsumeTopics(topic),
		kgo.ConsumeResetOffset(consumerResetOffset(cfg)),
		kgo.DisableAutoCommit(),
		kgo.FetchMinBytes(_1MB),
		kgo.FetchMaxWait(5 * time.Second),
	}

	tracer := kotel.NewTracer()
	opts = append(opts, kgo.WithHooks(tracer))

	client, err := kgo.NewClient(opts...)
	errkit.PanicIfErr(err)

	return client
}

func NewKafkaClientConsumerSingle(cfg *config.Config, consumerGroup string, topics ...string) *kgo.Client {
	brokers := strings.Split(cfg.GetKafkaBootstrapServers(), ",")
	opts := []kgo.Opt{
		kgo.SeedBrokers(brokers...),
		kgo.ConsumerGroup(consumerGroup),
		kgo.ConsumeTopics(topics...),
		kgo.ConsumeResetOffset(consumerResetOffset(cfg)),
		kgo.DisableAutoCommit(),
		kgo.FetchMaxWait(5 * time.Second),
	}

	tracer := kotel.NewTracer()
	opts = append(opts, kgo.WithHooks(tracer))

	client, err := kgo.NewClient(opts...)
	errkit.PanicIfErr(err)

	return client
}
