package a

import (
	"context"
	"errors"

	"go.opencensus.io/trace"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	oteltrace "go.opentelemetry.io/otel/trace"
)

var global oteltrace.Span

type holder struct {
	span oteltrace.Span
}

func Global(ctx context.Context) {
	_, global = otel.Tracer("a").Start(ctx, "global")
}

func Field(ctx context.Context, h *holder) {
	_, h.span = otel.Tracer("a").Start(ctx, "field")
}

func Parameter(ctx context.Context, span oteltrace.Span) error {
	ctx, span = otel.Tracer("a").Start(ctx, "parameter")
	if ctx == nil {
		return errors.New("nil")
	}
	span.End()
	return nil
}

func NamedResult(ctx context.Context) (err error) {
	_, span := otel.Tracer("a").Start(ctx, "named")
	if ctx != nil {
		return
	}
	defer span.End()
	return err
}

func Switch(ctx context.Context, n int) error {
	_, span := otel.Tracer("a").Start(ctx, "switch")
	switch n {
	case 0:
		return errors.New("zero")
	case 1:
		span.SetStatus(codes.Error, "one")
		span.RecordError(errors.New("one"))
		span.End()
		return errors.New("one")
	}
	span.End()
	return nil
}

func Select(ctx context.Context, c chan int) error {
	_, span := trace.StartSpan(ctx, "select")
	select {
	case <-c:
		return errors.New("received")
	case <-ctx.Done():
	}
	span.End()
	return nil
}

func Literal(ctx context.Context) func() error {
	return func() error {
		_, span := otel.Tracer("a").Start(ctx, "literal")
		if ctx == nil {
			return errors.New("nil")
		}
		defer span.End()
		return nil
	}
}

func Shadowed(ctx context.Context) {
	_, span := otel.Tracer("a").Start(ctx, "outer")
	{
		_, span := otel.Tracer("a").Start(ctx, "inner")
		span.End()
	}
	defer span.End()
}

func Loop(ctx context.Context, n int) error {
	for i := 0; i < n; i++ {
		_, span := otel.Tracer("a").Start(ctx, "loop")
		if i == 2 {
			return errors.New("two")
		}
		span.End()
	}
	return nil
}

func Goto(ctx context.Context) error {
	_, span := otel.Tracer("a").Start(ctx, "goto")
	if ctx == nil {
		goto fail
	}
	span.End()
	return nil
fail:
	return errors.New("fail")
}

func Deferred(ctx context.Context) error {
	_, span := otel.Tracer("a").Start(ctx, "deferred")
	defer func() {
		if ctx != nil {
			span.End()
		}
	}()
	return errors.New("deferred")
}
