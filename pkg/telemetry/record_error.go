package telemetry

import (
	"fmt"

	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

func RecordError(span trace.Span, err error) {
	if err == nil {
		return
	}

	safe := fmt.Errorf("operation failed (%T)", err)
	span.RecordError(safe)
	span.SetStatus(codes.Error, safe.Error())
}
