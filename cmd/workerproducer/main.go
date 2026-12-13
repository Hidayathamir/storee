package main

import (
	"context"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/outbound/messaging"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"github.com/Hidayathamir/storee/internal/provider"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/otelkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
)

func main() {
	cfg := config.NewConfig()

	logkit.SetupLogger(cfg)
	validatorkit.SetupValidator(cfg)

	db := provider.NewDatabase(cfg)
	producer := provider.NewKafkaClientProducer(cfg)

	var outboxRepository repository.OutboxRepository
	outboxRepository = repository.NewOutboxRepository(cfg)
	outboxRepository = repository.NewOutboxRepositoryMwLogger(outboxRepository)

	var outboxProducer messaging.OutboxProducer
	outboxProducer = messaging.NewOutboxProducer(cfg, db, producer, outboxRepository)
	outboxProducer = messaging.NewOutboxProducerMwLogger(outboxProducer)

	stopTraceProvider := telemetry.InitTraceProvider(cfg)
	defer stopTraceProvider()

	otelkit.ValidateAbleToExportSpan()

	stopLogProvider := telemetry.InitLogProvider(cfg)
	defer stopLogProvider()

	runProducerLoop(cfg, outboxProducer)
}

func runProducerLoop(cfg *config.Config, producer messaging.OutboxProducer) {
	ctx, cancel := context.WithCancel(context.Background())
	wg := &sync.WaitGroup{}

	logkit.Logger.Info("starting outbox producer worker")

	// The reason polling is used is because it needs no extra infrastructure,
	// at the cost of up to one interval (default 5s) of delay. The reason a
	// log-based relay (Debezium on Postgres WAL) is not used yet is because
	// it needs a replication slot and Kafka Connect to operate; add it only
	// when that latency hurts users.
	interval := time.Duration(cfg.GetOutboxPollIntervalSeconds()) * time.Second
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	cleanupInterval := time.Duration(cfg.GetOutboxCleanupIntervalSeconds()) * time.Second
	cleanupTicker := time.NewTicker(cleanupInterval)
	defer cleanupTicker.Stop()

	// The reason cleanup runs outside the produce transaction is because
	// that cycle holds SKIP LOCKED rows across Kafka sync, so a delete there
	// would extend lock holds, and produced rows would grow the table forever.
	runCleanup := func(ctx context.Context) {
		deleted, err := producer.CleanupProduced(ctx)
		if err != nil {
			logkit.Logger.WithContext(ctx).WithError(err).Error("outbox cleanup failed")
		} else if deleted > 0 {
			logkit.Logger.WithContext(ctx).WithField("deleted", deleted).Info("produced outbox records cleaned")
		}
	}
	runCleanup(ctx)

	wg.Add(2)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-ticker.C:
				err := producer.ProducePending(ctx)
				if err != nil {
					logkit.Logger.WithContext(ctx).WithError(err).Error("outbox produce failed")
				}
			case <-ctx.Done():
				err := producer.ProducePending(context.Background())
				if err != nil {
					logkit.Logger.WithError(err).Error("outbox final produce failed")
				}
				return
			}
		}
	}()
	go func() {
		defer wg.Done()
		for {
			select {
			case <-cleanupTicker.C:
				runCleanup(ctx)
			case <-ctx.Done():
				runCleanup(context.Background())
				return
			}
		}
	}()

	terminateSignals := make(chan os.Signal, 1)
	signal.Notify(terminateSignals, syscall.SIGINT, syscall.SIGTERM)

	s := <-terminateSignals
	logkit.Logger.Info("Got one of stop signals, shutting down outbox producer, SIGNAL NAME :", s)

	logkit.Logger.Info("canceling")
	cancel()
	logkit.Logger.Info("canceled")

	logkit.Logger.Info("wait for all producer cycle to finish")
	wg.Wait()
	logkit.Logger.Info("done waiting")

	logkit.Logger.Info("end process of outbox producer")
}
