package messaging

import (
	"context"
	"strconv"
	"time"

	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/twmb/franz-go/pkg/kgo"
	"gorm.io/gorm"
)

// BuildOutboxRecord builds the Kafka record for one pending outbox row.
//
// The row's Key is the per-entity partition key set by the producer that
// inserted it; an empty Key (rows written before keys were populated) leaves
// the record key unset so franz-go assigns the partition, as before. The
// x-idempotency-key header carries the outbox row id either way, so a
// crash-republish after a successful produce is still de-duplicated by the
// consumer on the same partition.
func BuildOutboxRecord(outbox entity.Outbox) *kgo.Record {
	record := &kgo.Record{
		Topic: outbox.Topic,
		Value: outbox.Payload,
		Headers: []kgo.RecordHeader{
			{Key: "x-idempotency-key", Value: []byte(strconv.FormatInt(outbox.ID, 10))},
		},
	}
	if outbox.Key != "" {
		record.Key = []byte(outbox.Key)
	}
	return record
}

func (p *OutboxProducerImpl) ProducePending(ctx context.Context) error {
	if p.Client == nil {
		logkit.Logger.WithContext(ctx).Warn("Kafka producer is disabled, skipping outbox produce")
		return nil
	}

	return p.DB.Transaction(func(tx *gorm.DB) error {
		return p.produceBatch(ctx, tx)
	})
}

// CleanupProduced hard-deletes produced rows older than the retention
// window, in bounded batches, each in its own transaction. It never joins
// the produce transaction: that cycle already holds SKIP LOCKED rows across
// Kafka sync, so a delete there would extend lock time and let a cleanup
// failure roll back produced marks. Pending and dead rows are never
// deleted here — dead rows stay as operator-visible failure evidence.
func (p *OutboxProducerImpl) CleanupProduced(ctx context.Context) (int64, error) {
	retention := p.Cfg.GetOutboxProducedRetentionSeconds()
	if retention < 0 {
		return 0, nil
	}

	batch := p.Cfg.GetOutboxCleanupBatchSize()
	var total int64
	for range p.Cfg.GetOutboxCleanupMaxBatches() {
		cutoff := time.Now().Add(-time.Duration(retention) * time.Second)

		var deleted int64
		err := p.DB.Transaction(func(tx *gorm.DB) error {
			var txErr error
			deleted, txErr = p.OutboxRepository.DeleteProducedOlderThan(ctx, tx, cutoff, batch)
			return txErr
		})
		if err != nil {
			return total, errkit.AddFuncName(err, "messaging.(*OutboxProducerImpl).CleanupProduced")
		}

		total += deleted
		if deleted < int64(batch) {
			break
		}
	}
	return total, nil
}

// produceBatch runs one poll cycle inside tx: fetch due rows, produce each,
// record failures so a poison row backs off (and eventually goes dead)
// instead of being re-fetched first every cycle, and skip same-key
// successors of a row that just failed so per-entity order is preserved
// within the batch.
func (p *OutboxProducerImpl) produceBatch(ctx context.Context, tx *gorm.DB) error {
	outboxes := entity.OutboxList{}
	err := p.OutboxRepository.FindPending(ctx, tx, &outboxes, p.Cfg.GetOutboxBatchSize())
	if err != nil {
		return errkit.AddFuncName(err, "messaging.(*OutboxProducerImpl).produceBatch")
	}

	if len(outboxes) == 0 {
		return nil
	}

	var producedIDs []int64
	blockedKeys := map[string]bool{}
	for _, outbox := range outboxes {
		if outbox.Key != "" && blockedKeys[outbox.Topic+"\x00"+outbox.Key] {
			continue
		}

		recordCtx := telemetry.ExtractTraceContext(ctx, outbox.TraceContext)
		record := BuildOutboxRecord(outbox)

		result := p.Client.ProduceSync(recordCtx, record)
		err = result.FirstErr()
		if err != nil {
			attempts := outbox.AttemptCount + 1
			next, dead := RetryPlan(attempts, time.Now(), p.Cfg)
			status := entity.OutboxStatusPending
			var nextPtr *time.Time
			if dead {
				status = entity.OutboxStatusDead
			} else {
				nextPtr = &next
			}

			if ferr := p.OutboxRepository.RecordFailure(ctx, tx, outbox.ID, status, attempts, nextPtr, truncateLastError(err.Error())); ferr != nil {
				return errkit.AddFuncName(ferr, "messaging.(*OutboxProducerImpl).produceBatch")
			}

			entry := logkit.Logger.WithContext(ctx).WithError(err).
				WithField("outbox_id", outbox.ID).
				WithField("topic", outbox.Topic).
				WithField("key", outbox.Key).
				WithField("attempts", attempts).
				WithField("status", status)
			if dead {
				entry.Error("outbox record exhausted retries, marked dead")
			} else {
				entry.WithField("next_attempt_at", next).Warn("failed to produce outbox record to Kafka, will retry")
			}

			if outbox.Key != "" {
				blockedKeys[outbox.Topic+"\x00"+outbox.Key] = true
			}
			continue
		}

		producedIDs = append(producedIDs, outbox.ID)
	}

	if len(producedIDs) > 0 {
		err = p.OutboxRepository.MarkProduced(ctx, tx, producedIDs)
		if err != nil {
			return errkit.AddFuncName(err, "messaging.(*OutboxProducerImpl).produceBatch")
		}
	}

	logkit.Logger.WithContext(ctx).
		WithField("produced", len(producedIDs)).
		WithField("total", len(outboxes)).
		Debug("outbox produce cycle complete")

	return nil
}
