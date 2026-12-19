package main

import "context"

func handOff(ctx context.Context, ctxs chan<- context.Context) {
	ctx, cancel := context.WithCancel(ctx)
	_ = cancel
	ctxs <- ctx
}
