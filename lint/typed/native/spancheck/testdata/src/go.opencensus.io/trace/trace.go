package trace

import "context"

type StartOption func(*StartOptions)

type StartOptions struct{}

type SpanContext struct{}

type Status struct {
	Code    int32
	Message string
}

type Span struct{}

func (s *Span) End() {}

func (s *Span) IsRecordingEvents() bool { return false }

func (s *Span) SetStatus(status Status) {}

func StartSpan(ctx context.Context, name string, o ...StartOption) (context.Context, *Span) {
	return ctx, &Span{}
}

func StartSpanWithRemoteParent(ctx context.Context, name string, parent SpanContext, o ...StartOption) (context.Context, *Span) {
	return ctx, &Span{}
}
