package main

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/stretchr/testify/require"
)

func TestProducerStopsWithinBudget(t *testing.T) {
	const budget = 400 * time.Millisecond
	for name, test := range map[string]struct {
		produce func(ctx context.Context) error
		atLeast time.Duration
	}{
		"backlog never ends": {func(ctx context.Context) error { <-ctx.Done(); return ctx.Err() }, budget / 2},
		"broker ignores ctx": {func(context.Context) error { select {} }, budget},
		"nothing left":       {func(context.Context) error { return nil }, 0},
	} {
		t.Run(name, func(t *testing.T) {
			var cleanups atomic.Int64
			producer := &mock.OutboxProducerMock{
				ProducePendingFunc:  test.produce,
				CleanupProducedFunc: func(context.Context) (int64, error) { cleanups.Add(1); return 0, nil },
			}
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			started := time.Now()
			runProducerLoop(ctx, config.NewConfig(), producer, budget)
			took := time.Since(started)
			require.GreaterOrEqual(t, took, test.atLeast)
			require.Less(t, took, budget+300*time.Millisecond)
			require.Len(t, producer.ProducePendingCalls(), 1, "one last cycle runs")
			require.Equal(t, int64(1), cleanups.Load(), "only the startup cleanup runs")
		})
	}
}
