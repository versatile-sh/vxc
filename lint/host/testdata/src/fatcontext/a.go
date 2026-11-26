package fatcontext

import "context"

type S struct{ ctx context.Context }

func Loop(ctx context.Context) {
	for i := 0; i < 3; i++ {
		ctx = context.WithValue(ctx, "k", i) // want "nested context in loop"
	}
}

func Lit(ctx context.Context) {
	f := func() {
		ctx = context.WithValue(ctx, "k", 1) // want "nested context in function literal"
	}
	f()
}

func Ptr(s *S) {
	s.ctx = context.WithValue(s.ctx, "k", 1)
}

func Ptr2(s *S) {
	ctx := s.ctx
	ctx = context.WithValue(ctx, "k", 1)
	s.ctx = ctx
}
