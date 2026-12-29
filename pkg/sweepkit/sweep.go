package sweepkit

import (
	"context"

	"github.com/Hidayathamir/storee/pkg/logkit"
)

// Each calls handle for every id until ctx ends. Handle reports whether it
// changed the row. A failed id is logged and returned, and the others still run.
func Each(ctx context.Context, name string, ids []int64, handle func(id int64) (bool, error)) (done int, failedIDs []int64) {
	failedIDs = []int64{}
	for _, id := range ids {
		if ctx.Err() != nil {
			break
		}
		changed, err := handle(id)
		if err != nil {
			// The reason the failed id is handed back is because the worker then skips it in the next batch of this tick; otherwise a full head of bad rows would starve the later ones.
			logkit.Logger.WithContext(ctx).WithError(err).WithField("order_id", id).WithField("sweep", name).
				Error("sweep step failed, will retry on next sweep")
			failedIDs = append(failedIDs, id)
			continue
		}
		if changed {
			done++
		}
	}
	return done, failedIDs
}
