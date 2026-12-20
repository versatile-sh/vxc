package main

import "context"

func handOff(ctx context.Context, cancels chan<- context.CancelFunc) context.Context {
	ctx, cancel := context.WithCancel(ctx)
	cancels <- cancel
	return ctx
}
