package messaging

import (
	"context"
	"errors"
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

	// The reason one call drains the whole due backlog is because repeat
	// cycles run while the previous cycle fetched a full batch, instead
	// of stopping after a single batch per poll tick. Each cycle commits
	// its own transaction, so a later cycle never holds locks (or loses
	// produced marks) for rows already sent; fetched rows always leave the
	// due set when their cycle commits (produced, backed off, dead, or
	// excluded as a blocked successor), so the loop makes progress every
	// iteration.
	batchSize := p.Cfg.GetOutboxBatchSize()
	for {
		var fetched int
		err := p.DB.Transaction(func(tx *gorm.DB) error {
			var txErr error
			fetched, txErr = p.produceBatch(ctx, tx)
			return txErr
		})
		if err != nil {
			return err
		}
		if fetched < batchSize || ctx.Err() != nil {
			return nil
		}
	}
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

// produceBatch runs one poll cycle inside tx: fetch due rows, produce them
// in dependency levels, record failures so a poison row backs off (and
// eventually goes dead) instead of being re-fetched first every cycle, and
// skip same-key successors of a row that just failed so per-entity order
// is preserved within the batch.
//
// Rows are fetched in created_at,id order. A row's level is the number of
// earlier fetched rows sharing its (topic,key); empty-key rows are level
// 0. Levels run sequentially, one variadic ProduceSync call per level, so
// a same-key successor is never sent before its predecessor's produce
// resolves. Within a level no two rows share a key, so the broker append
// order per partition matches the fetch order per key.
func (p *OutboxProducerImpl) produceBatch(ctx context.Context, tx *gorm.DB) (int, error) {
	outboxes := entity.OutboxList{}
	err := p.OutboxRepository.FindPending(ctx, tx, &outboxes, p.Cfg.GetOutboxBatchSize())
	if err != nil {
		return 0, errkit.AddFuncName(err, "messaging.(*OutboxProducerImpl).produceBatch")
	}

	if len(outboxes) == 0 {
		return 0, nil
	}

	type batchItem struct {
		outbox entity.Outbox
		record *kgo.Record
	}
	counts := map[string]int{}
	levels := map[int][]batchItem{}
	maxLevel := 0
	for _, outbox := range outboxes {
		level := 0
		if outbox.Key != "" {
			key := outbox.Topic + "\x00" + outbox.Key
			level = counts[key]
			counts[key]++
		}
		if level > maxLevel {
			maxLevel = level
		}
		record := BuildOutboxRecord(outbox)
		// The reason each record gets its own trace parent is because
		// franz-go keeps a non-nil record context and the kotel hook starts
		// the publish span from it, so one variadic call still traces each row
		// to its producer.
		record.Context = telemetry.ExtractTraceContext(ctx, outbox.TraceContext)
		levels[level] = append(levels[level], batchItem{outbox: outbox, record: record})
	}

	var producedIDs []int64
	blockedKeys := map[string]bool{}
	for level := 0; level <= maxLevel; level++ {
		var send []batchItem
		for _, item := range levels[level] {
			if item.outbox.Key != "" && blockedKeys[item.outbox.Topic+"\x00"+item.outbox.Key] {
				continue
			}
			send = append(send, item)
		}
		if len(send) == 0 {
			continue
		}

		records := make([]*kgo.Record, len(send))
		for i, item := range send {
			records[i] = item.record
		}
		// The reason results are mapped back by record identity is because
		// one variadic call enqueues every record and waits once, not once per
		// record, and results arrive in completion order, never by position.
		results := p.Client.ProduceSync(ctx, records...)
		resultByRecord := make(map[*kgo.Record]error, len(results))
		for _, result := range results {
			resultByRecord[result.Record] = result.Err
		}

		for _, item := range send {
			outbox := item.outbox
			err, ok := resultByRecord[item.record]
			if !ok {
				err = errors.New("missing produce result")
			}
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
					return 0, errkit.AddFuncName(ferr, "messaging.(*OutboxProducerImpl).produceBatch")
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
	}

	if len(producedIDs) > 0 {
		err = p.OutboxRepository.MarkProduced(ctx, tx, producedIDs)
		if err != nil {
			return 0, errkit.AddFuncName(err, "messaging.(*OutboxProducerImpl).produceBatch")
		}
	}

	logkit.Logger.WithContext(ctx).
		WithField("produced", len(producedIDs)).
		WithField("total", len(outboxes)).
		Debug("outbox produce cycle complete")

	return len(outboxes), nil
}
