package messaging

import (
	"context"

	"github.com/Hidayathamir/storee/internal/usecase/idempotencyusecase"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/sirupsen/logrus"
	"github.com/twmb/franz-go/pkg/kgo"
)

func idempotencyKey(record *kgo.Record) string {
	for _, h := range record.Headers {
		if h.Key == "x-idempotency-key" {
			return string(h.Value)
		}
	}
	return ""
}

func IdempotencyHandlerSingle(usecase idempotencyusecase.IdempotencyUsecase, consumerGroup string, handler ConsumerHandlerSingle) ConsumerHandlerSingle {
	return func(ctx context.Context, record *kgo.Record) error {
		key := idempotencyKey(record)
		if key == "" {
			logkit.Logger.WithContext(ctx).Warn("record missing x-idempotency-key, processing without idempotency check")
			return handler(ctx, record)
		}

		isNew, err := usecase.InsertIfNotExists(ctx, key, consumerGroup, record.Topic, record.Partition, record.Offset)
		if err != nil {
			logkit.Logger.WithContext(ctx).WithError(err).Error("idempotency check failed, processing without idempotency")
			return handler(ctx, record)
		}

		if !isNew {
			logkit.Logger.WithContext(ctx).WithFields(logrus.Fields{
				"idempotency_key": key,
				"topic":           record.Topic,
				"partition":       record.Partition,
				"offset":          record.Offset,
			}).Info("duplicate message skipped")
			return nil
		}

		// Delete on handler failure: the offset is rewound for redelivery, and
		// the row inserted above would otherwise make that redelivery look
		// like an already-processed duplicate that commits away.
		if err := handler(ctx, record); err != nil {
			clearIdempotencyKey(ctx, usecase, key, consumerGroup)
			return err
		}
		return nil
	}
}

// clearIdempotencyKey removes the de-dup row inserted before a failed handler
// run, so the redelivered record executes again. A delete failure is logged
// and swallowed: the record already failed, and a spurious second error would
// not change the retry/DLQ routing.
func clearIdempotencyKey(ctx context.Context, usecase idempotencyusecase.IdempotencyUsecase, key, consumerGroup string) {
	if err := usecase.Delete(ctx, key, consumerGroup); err != nil {
		logkit.Logger.WithContext(ctx).WithError(err).WithFields(logrus.Fields{
			"idempotency_key": key,
			"consumer_group":  consumerGroup,
		}).Error("idempotency delete on handler error failed")
	}
}

func IdempotencyHandlerBatch(usecase idempotencyusecase.IdempotencyUsecase, consumerGroup string, handler ConsumerHandlerBatch) ConsumerHandlerBatch {
	return func(ctx context.Context, records []*kgo.Record) error {
		filtered := make([]*kgo.Record, 0, len(records))
		for _, record := range records {
			key := idempotencyKey(record)
			if key == "" {
				logkit.Logger.WithContext(ctx).Warn("record missing x-idempotency-key, including in batch without idempotency check")
				filtered = append(filtered, record)
				continue
			}

			isNew, err := usecase.InsertIfNotExists(ctx, key, consumerGroup, record.Topic, record.Partition, record.Offset)
			if err != nil {
				logkit.Logger.WithContext(ctx).WithError(err).Error("idempotency check failed, including record without idempotency")
				filtered = append(filtered, record)
				continue
			}

			if !isNew {
				logkit.Logger.WithContext(ctx).WithFields(logrus.Fields{
					"idempotency_key": key,
					"topic":           record.Topic,
					"partition":       record.Partition,
					"offset":          record.Offset,
				}).Info("duplicate message skipped in batch")
				continue
			}

			filtered = append(filtered, record)
		}

		if len(filtered) == 0 {
			return nil
		}

		// Delete every attempted key on failure: the batch is rewound for
		// redelivery, and leftover rows would make it duplicate-skip.
		if err := handler(ctx, filtered); err != nil {
			for _, record := range filtered {
				if key := idempotencyKey(record); key != "" {
					clearIdempotencyKey(ctx, usecase, key, consumerGroup)
				}
			}
			return err
		}
		return nil
	}
}
