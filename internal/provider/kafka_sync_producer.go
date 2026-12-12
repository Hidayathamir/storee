package provider

import (
	"context"

	"github.com/twmb/franz-go/pkg/kgo"
)

// SyncProducer is the synchronous produce seam shared by the consumer retry/
// DLQ path and the outbox poller. *kgo.Client satisfies it; tests substitute a
// scripted producer without a live broker. It lives here, not in either
// messaging layer, so neither layer imports the other for the seam.
type SyncProducer interface {
	ProduceSync(ctx context.Context, rs ...*kgo.Record) kgo.ProduceResults
}
