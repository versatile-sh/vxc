package trace

import (
	"context"

	"go.opentelemetry.io/otel/codes"
)

type TracerOption interface{}

type SpanStartOption interface{}

type SpanEndOption interface{}

type EventOption interface{}

type Tracer interface {
	Start(ctx context.Context, spanName string, opts ...SpanStartOption) (context.Context, Span)
}

type Span interface {
	End(options ...SpanEndOption)
	IsRecording() bool
	RecordError(err error, options ...EventOption)
	SetStatus(code codes.Code, description string)
}
