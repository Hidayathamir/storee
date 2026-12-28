package main

import (
	"context"
	"sync"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/outbound/messaging"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"github.com/Hidayathamir/storee/internal/provider"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/otelkit"
	"github.com/Hidayathamir/storee/pkg/shutdown"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
)

func main() {
	cfg := config.NewConfig()

	logkit.SetupLogger(cfg)
	validatorkit.SetupValidator(cfg)

	db := provider.NewDatabase(cfg)
	producer := provider.NewKafkaClientProducer(cfg)
	defer producer.Close()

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

	ctx, cancel := shutdown.Signal()
	defer cancel()
	runProducerLoop(ctx, cfg, outboxProducer, shutdown.Drain)
}

// runProducerLoop produces until ctx ends, then finishes within the budget.
func runProducerLoop(ctx context.Context, cfg *config.Config, producer messaging.OutboxProducer, budget time.Duration) {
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
				// The reason the last cycle has a deadline is because new writes can keep every batch full, and rows left behind stay pending for the next start.
				finalCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), budget/2)
				defer cancel()
				err := producer.ProducePending(finalCtx)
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
				return
			}
		}
	}()

	<-ctx.Done()
	logkit.Logger.Info("got a stop signal, shutting down outbox producer")
	if !shutdown.Wait(wg, budget) {
		logkit.Logger.Warn("outbox producer did not finish in time, unfinished work is left for the next start")
		return
	}

	logkit.Logger.Info("end process of outbox producer")
}
