package logrushook

import (
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ logrus.Hook = &OtelHook{}

type OtelHook struct{}

func NewOtelHook() *OtelHook {
	return &OtelHook{}
}

func (h *OtelHook) Levels() []logrus.Level {
	return logrus.AllLevels
}

// SafeFields keeps numeric identifiers and counts while excluding payloads.
func SafeFields(fields logrus.Fields) logrus.Fields {
	safe := logrus.Fields{}
	for _, key := range []string{"id", "user_id", "product_id", "variant_id", "order_id", "seller_id", "cart_id", "category_id", "voucher_id", "payment_id", "image_id", "quantity", "count", "total", "limit", "offset"} {
		switch value := fields[key].(type) {
		case int, int32, int64, uint, uint32, uint64:
			safe[key] = value
		}
	}
	return safe
}

func (h *OtelHook) Fire(entry *logrus.Entry) error {
	for key := range entry.Data {
		switch key {
		case "fields":
			fields, _ := entry.Data[key].(logrus.Fields)
			entry.Data[key] = SafeFields(fields)
		case "err", "error":
			switch value := entry.Data[key].(type) {
			case errkit.SafeText:
			case error:
				entry.Data[key] = errkit.Describe(value)
			default:
				if value != nil && value != "" {
					entry.Data[key] = "operation failed"
				}
			}
		case "source", "topic", "partition", "offset", "consumer_group", "attempt", "rows", "elapsed", "outbox_id", "next_attempt_at", "service", "deleted",
			"stack", "panic_type", "attempts", "status", "produced", "total", "idempotency_key", "retry_topic", "retry_count", "dlq_topic",
			"order_id", "product_id", "variant_id", "flash_quantity", "trigger", "scanned", "done", "step", "sweep", "failed":
		default:
			delete(entry.Data, key)
		}
	}
	ctx := entry.Context
	if ctx == nil {
		return nil
	}

	traceID := telemetry.GetTraceID(ctx)
	if traceID != "" {
		entry.Data["trace_id"] = traceID
	}

	spanID := telemetry.GetSpanID(ctx)
	if spanID != "" {
		entry.Data["span_id"] = spanID
	}

	telemetry.EmitLogEntry(entry)

	return nil
}
