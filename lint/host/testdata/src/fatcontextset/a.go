package fatcontextset

import "context"

type S struct{ ctx context.Context }

func Loop(ctx context.Context) {
	for i := 0; i < 3; i++ {
		ctx = context.WithValue(ctx, "k", i)
	}
}

func Lit(ctx context.Context) {
	f := func() {
		ctx = context.WithValue(ctx, "k", 1)
	}
	f()
}

func Ptr(s *S) {
	ctx := s.ctx
	ctx = context.WithValue(ctx, "k", 1)
	s.ctx = ctx // want "potential nested context in struct pointer"
}
