package main

import (
	"context"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/stretchr/testify/require"
)

func TestCleanerStopsWithinBudget(t *testing.T) {
	const budget = 300 * time.Millisecond
	cfg := config.NewConfig()
	cfg.Set(config.IdempotencyCleanupIntervalSeconds, 1)
	started := make(chan struct{}, 1)
	usecase := &mock.IdempotencyUsecaseMock{DeleteOlderThanFunc: func(context.Context, time.Duration) (int64, error) {
		started <- struct{}{}
		select {}
	}}
	ctx, cancel := context.WithCancel(context.Background())
	var stopped time.Time
	go func() {
		<-started
		stopped = time.Now()
		cancel()
	}()
	runCleaner(ctx, cfg, usecase, budget)
	require.Less(t, time.Since(stopped), budget+300*time.Millisecond)

	idle := &mock.IdempotencyUsecaseMock{}
	runCleaner(ctx, cfg, idle, budget)
	require.Empty(t, idle.DeleteOlderThanCalls(), "shutdown must not start new work")
}
