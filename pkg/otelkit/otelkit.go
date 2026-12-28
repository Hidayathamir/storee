package otelkit

import (
	"context"
	"os"
	"path/filepath"
	"time"

	"github.com/Hidayathamir/storee/pkg/logkit"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/sdk/trace"
)

const (
	flushTimeout   = 5 * time.Second
	validateBudget = 60 * time.Second
	retryInterval  = 1 * time.Second
)

// ValidateAbleToExportSpan probes optional telemetry without delaying startup.
func ValidateAbleToExportSpan() {
	go validateExport()
}

func validateExport() {
	role := filepath.Base(os.Args[0])
	if role == "" || role == "." || role == "/" {
		role = "app"
	}
	tracer := otel.Tracer("manual-validation-" + role)
	_, span := tracer.Start(context.Background(), "startup-check-"+role)
	span.SetAttributes(attribute.String("check", "startup"))
	span.End()

	tp, ok := otel.GetTracerProvider().(*trace.TracerProvider)
	if !ok {
		return
	}

	deadline := time.Now().Add(validateBudget)
	var err error
	for attempt := 1; ; attempt++ {
		flushCtx, cancel := context.WithTimeout(context.Background(), flushTimeout)
		err = tp.ForceFlush(flushCtx)
		cancel()

		if err == nil {
			logkit.Logger.WithField("attempt", attempt).Info("Successfully sent manual trace for role " + role)
			return
		}
		if attempt == 1 {
			logkit.Logger.Warn("trace flush failed; continuing startup and retrying in background")
		}
		if time.Now().After(deadline) {
			break
		}
		time.Sleep(retryInterval)
	}

	logkit.Logger.Error("trace flush still failing; startup probe stopped")
}
