package main

import (
	"context"
	"sync"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"github.com/Hidayathamir/storee/internal/provider"
	"github.com/Hidayathamir/storee/internal/usecase/idempotencyusecase"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/shutdown"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
)

func main() {
	cfg := config.NewConfig()

	logkit.SetupLogger(cfg)
	validatorkit.SetupValidator(cfg)

	db := provider.NewDatabase(cfg)

	var idempotencyRepo repository.IdempotencyRepository
	idempotencyRepo = repository.NewIdempotencyRepository(cfg)
	idempotencyRepo = repository.NewIdempotencyRepositoryMwLogger(idempotencyRepo)

	var idempotencyUsecase idempotencyusecase.IdempotencyUsecase
	idempotencyUsecase = idempotencyusecase.NewIdempotencyUsecase(cfg, db, idempotencyRepo)
	idempotencyUsecase = idempotencyusecase.NewIdempotencyUsecaseMwLogger(idempotencyUsecase)

	stopTraceProvider := telemetry.InitTraceProvider(cfg)
	defer stopTraceProvider()

	stopLogProvider := telemetry.InitLogProvider(cfg)
	defer stopLogProvider()

	ctx, cancel := shutdown.Signal()
	defer cancel()
	runCleaner(ctx, cfg, idempotencyUsecase, shutdown.Drain)
}

// runCleaner deletes old markers until ctx ends. It skips a last cleanup, because
// the next start does the same work.
func runCleaner(ctx context.Context, cfg *config.Config, usecase idempotencyusecase.IdempotencyUsecase, budget time.Duration) {
	wg := &sync.WaitGroup{}

	logkit.Logger.Info("starting idempotency cleanup worker")

	interval := time.Duration(cfg.GetIdempotencyCleanupIntervalSeconds()) * time.Second
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-ticker.C:
				deleted, err := usecase.DeleteOlderThan(ctx, 7*24*time.Hour)
				if err != nil {
					logkit.Logger.WithContext(ctx).WithError(err).Error("idempotency cleanup failed")
				} else if deleted > 0 {
					logkit.Logger.WithContext(ctx).WithField("deleted", deleted).Info("idempotency records cleaned")
				}
			case <-ctx.Done():
				return
			}
		}
	}()

	<-ctx.Done()
	logkit.Logger.Info("got a stop signal, shutting down idempotency cleaner")
	if !shutdown.Wait(wg, budget) {
		logkit.Logger.Warn("idempotency cleaner did not finish in time, unfinished work is left for the next start")
		return
	}

	logkit.Logger.Info("end process of idempotency cleaner")
}
