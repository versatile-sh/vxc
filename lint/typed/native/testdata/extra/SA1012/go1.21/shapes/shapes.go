package shapes

import (
	"context"
	stdctx "context"
	"net/http"
	"os/exec"

	other "example.com/context"
)

type alias = context.Context

type chained = alias

type defined context.Context

type embedding interface{ context.Context }

type T struct {
	fn func(context.Context)
}

func (T) value(context.Context, int)         {}
func (*T) pointer(ctx context.Context)       {}
func (T) none()                              {}
func (T) later(int, context.Context)         {}
func (T) variadic(...context.Context)        {}
func (T) aliased(alias)                      {}
func (T) chain(chained)                      {}
func (T) defined(defined)                    {}
func (T) embedding(embedding)                {}
func (T) pointerTo(*context.Context)         {}
func (T) other(other.Context)                {}
func (T) any(interface{})                    {}
func (T) fun(func(context.Context))          {}
func (T) result(context.Context) func(error) { return nil }

type doer interface {
	Do(ctx context.Context) error
	Other(err error)
}

func plain(ctx context.Context)                         {}
func second(n *int, ctx context.Context)                {}
func generic[V any](ctx context.Context, v V)           {}
func constrained[C context.Context](c C)                {}
func typed[C any](c C)                                  {}
func returns(ctx context.Context) context.Context       { return ctx }
func many(ctx context.Context, more ...context.Context) {}

type box[V any] struct{}

func (box[V]) put(ctx context.Context, v V) {}

func calls(t T, p *T, d doer, b box[int]) {
	plain(nil)
	plain((nil))
	(plain)(nil)
	(plain)((nil))
	second(nil, nil)
	t.value(nil, 1)
	p.pointer(nil)
	(*p).pointer(nil)
	(&t).pointer(nil)
	t.later(1, nil)
	t.variadic(nil)
	t.variadic(nil, nil)
	t.aliased(nil)
	t.chain(nil)
	t.defined(nil)
	t.embedding(nil)
	t.pointerTo(nil)
	t.other(nil)
	t.any(nil)
	t.fun(nil)
	t.result(nil)(nil)
	t.fn(nil)
	d.Do(nil)
	d.Other(nil)
	b.put(nil, 1)
	box[string]{}.put(nil, "x")
	generic(nil, 1)
	generic[int](nil, 1)
	(generic[int])(nil, 1)
	constrained[context.Context](nil)
	typed[context.Context](nil)
	returns(returns(nil))
	many(nil)
	many(nil, nil, nil)
	other.With(nil)
}

func expressions(t T, p *T, d doer) {
	T.value(t, nil, 1)
	(*T).pointer(nil, nil)
	(*T).pointer(p, nil)
	(*T).pointer(nil, context.TODO())
	T.none(t)
	doer.Do(nil, nil)
	doer.Do(d, nil)
	doer.Other(nil, nil)
	value := t.value
	value(nil, 1)
	fn := plain
	fn(nil)
	func(ctx context.Context) {}(nil)
}

func standard() {
	context.WithCancel(nil)
	stdctx.WithValue(nil, 1, 2)
	_, _ = http.NewRequestWithContext(nil, "GET", "/", nil)
	_ = exec.CommandContext(nil, "x")
	_, _ = http.NewRequest("GET", "/", nil)
	_ = context.Context(nil)
	_ = (context.Context)(nil)
	_ = alias(nil)
	defer plain(nil)
	go plain(nil)
	panic(nil)
}

func shadowed() {
	nil := context.Background()
	plain(nil)
	second(new(int), nil)
}

func typedNil() {
	var ctx context.Context
	plain(ctx)
	plain(context.Context(nil))
	plain(alias(nil))
	_ = append([]context.Context(nil), nil)
}
