package shutdown

import (
	"context"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

const (
	// Drain is the time for work in progress. Unfinished work is redelivered.
	Drain = 18 * time.Second
	// Telemetry is the time for each final trace or log export.
	Telemetry = 3 * time.Second
	// StopGrace is the container stop grace period in docker-compose.yml. It
	// must cover the drain and both final exports.
	StopGrace = 30 * time.Second
)

// Signal returns a context that ends at the first stop signal.
func Signal() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
}

// Wait waits for the group and reports false when the budget runs out first.
func Wait(wg *sync.WaitGroup, budget time.Duration) bool {
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
		return true
	case <-time.After(budget):
		return false
	}
}
