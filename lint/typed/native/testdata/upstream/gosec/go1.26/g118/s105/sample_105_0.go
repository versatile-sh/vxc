package main

import "context"

func handOff(ctx context.Context, ctxs chan<- context.Context) {
	ctx, cancel := context.WithCancel(ctx) //@ diag("G118: context cancellation function returned by WithCancel/WithTimeout/WithDeadline is not called")
	_ = cancel
	ctxs <- ctx
}
