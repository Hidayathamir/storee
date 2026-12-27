package logrushook

import (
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

func (h *OtelHook) Fire(entry *logrus.Entry) error {
	for key := range entry.Data {
		switch key {
		case "source", "fields", "err", "topic", "partition", "offset", "consumer_group", "attempt", "rows", "elapsed", "outbox_id", "next_attempt_at", "service", "event":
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
