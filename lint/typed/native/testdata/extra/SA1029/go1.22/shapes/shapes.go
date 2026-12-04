package shapes

import (
	"context"
)

type key string

type alias = string

type intAlias = int

type fn func()

type cmp struct{ a int }

type generic[T any] struct{ v T }

func shapes(ctx context.Context, f func(), s []int, m map[int]int, c chan int, x any, k key) {
	context.WithValue(ctx, "k", 1)
	context.WithValue(ctx, 1, 1)
	context.WithValue(ctx, k, 1)
	context.WithValue(ctx, key("k"), 1)
	context.WithValue(ctx, alias("k"), 1)
	context.WithValue(ctx, intAlias(1), 1)
	context.WithValue(ctx, struct{}{}, 1)
	context.WithValue(ctx, struct{ a int }{}, 1)
	context.WithValue(ctx, cmp{}, 1)
	context.WithValue(ctx, f, 1)
	context.WithValue(ctx, s, 1)
	context.WithValue(ctx, m, 1)
	context.WithValue(ctx, c, 1)
	context.WithValue(ctx, x, 1)
	context.WithValue(ctx, [2]fn{}, 1)
	context.WithValue(ctx, generic[func()]{}, 1)
	context.WithValue(ctx, generic[int]{}, 1)
	context.WithValue(ctx, &cmp{}, 1)
	context.WithValue(ctx, 1.5, 1)
	context.WithValue(ctx, nil, 1)
	defer context.WithValue(ctx, "d", 1)
	go context.WithValue(ctx, "g", 1)
	func() {
		context.WithValue(ctx, "c", 1)
	}()
}

func generic2[K comparable, S ~[]int](ctx context.Context, k K, s S) {
	context.WithValue(ctx, k, 1)
	context.WithValue(ctx, s, 1)
}
