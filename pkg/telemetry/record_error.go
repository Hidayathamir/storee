package telemetry

import (
	"errors"

	"github.com/Hidayathamir/storee/pkg/errkit"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

func RecordError(span trace.Span, err error) {
	if err == nil {
		return
	}

	safe := errors.New(string(errkit.Describe(err)))
	span.RecordError(safe)
	span.SetStatus(codes.Error, safe.Error())
}
