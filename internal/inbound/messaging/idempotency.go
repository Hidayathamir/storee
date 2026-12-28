package messaging

import (
	"context"
	"errors"
	"strings"

	"github.com/Hidayathamir/storee/internal/usecase/idempotencyusecase"
	"github.com/Hidayathamir/storee/pkg/errkit"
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

// idempotencyMeta builds the de-dup identity of one record for RunDedupeTx.
func idempotencyMeta(record *kgo.Record, consumerGroup, key string) idempotencyusecase.Meta {
	group := consumerGroup
	if target := strings.TrimSpace(recordHeader(record, "x-consumer-group")); target != "" {
		group = logicalConsumerGroup(target)
	}
	return idempotencyusecase.Meta{
		Key:           key,
		ConsumerGroup: group,
		Topic:         record.Topic,
		Partition:     record.Partition,
		Offset:        record.Offset,
	}
}

// IdempotencyHandlerSingle wraps handler so the de-dup row and the handler's
// DB writes commit in one transaction via RunDedupeTx. A duplicate returns nil
// without running handler. A handler error rolls the transaction back, so
// redelivery runs handler again; RunDedupeTx already wraps that error.
// Records without an x-idempotency-key run handler bare.
func IdempotencyHandlerSingle(usecase idempotencyusecase.IdempotencyUsecase, consumerGroup string, handler ConsumerHandlerSingle) ConsumerHandlerSingle {
	return func(ctx context.Context, record *kgo.Record) error {
		key := idempotencyKey(record)
		if key == "" {
			logkit.Logger.WithContext(ctx).Warn("record missing x-idempotency-key, processing without idempotency check")
			return handler(ctx, record)
		}

		meta := idempotencyMeta(record, consumerGroup, key)
		duplicate, err := usecase.RunDedupeTx(ctx, meta, func(txCtx context.Context) error {
			return handler(txCtx, record)
		})
		if err != nil {
			return err
		}
		if duplicate {
			logkit.Logger.WithContext(ctx).WithFields(logrus.Fields{
				"idempotency_key": key,
				"topic":           record.Topic,
				"partition":       record.Partition,
				"offset":          record.Offset,
			}).Info("duplicate message skipped")
			return nil
		}
		return nil
	}
}

// IdempotencyHandlerSinglePostInsert wraps an external-effect handler (email):
// handler runs first, then the de-dup row is written. A handler error writes
// no row, so redelivery runs handler again. A crash after the external effect
// but before the row therefore re-sends on redelivery, which is benign: the
// provider send is guarded again by the stable Message-ID. A duplicate row
// (InsertIfNotExists reporting not-new) does not skip handler; the insert is
// a no-op and nil is returned. Insert failure is logged and swallowed, so the
// record still succeeds (fail-open).
func IdempotencyHandlerSinglePostInsert(usecase idempotencyusecase.IdempotencyUsecase, consumerGroup string, handler ConsumerHandlerSingle) ConsumerHandlerSingle {
	return func(ctx context.Context, record *kgo.Record) error {
		key := idempotencyKey(record)
		if key == "" {
			logkit.Logger.WithContext(ctx).Warn("record missing x-idempotency-key, processing without idempotency check")
			return handler(ctx, record)
		}

		group := recordConsumerGroup(record, consumerGroup)
		checker, ok := usecase.(interface {
			IsMarked(context.Context, string, string) (bool, error)
		})
		if !ok {
			return errkit.AddFuncName(errors.New("missing delivery marker reader"), "messaging.IdempotencyHandlerSinglePostInsert")
		}
		marked, err := checker.IsMarked(ctx, key, group)
		if err != nil {
			return errkit.AddFuncName(err, "messaging.IdempotencyHandlerSinglePostInsert")
		}
		if marked {
			return nil
		}
		if err := handler(ctx, record); err != nil {
			return errkit.AddFuncName(err, "messaging.IdempotencyHandlerSinglePostInsert")
		}
		if _, err := usecase.InsertIfNotExists(ctx, key, group, record.Topic, record.Partition, record.Offset); err != nil {
			logkit.Logger.WithContext(ctx).WithError(err).WithFields(logrus.Fields{
				"idempotency_key": key,
				"consumer_group":  group,
				"topic":           record.Topic,
				"partition":       record.Partition,
				"offset":          record.Offset,
			}).Error("idempotency insert after handler failed, processing without idempotency")
		}
		return nil
	}
}
