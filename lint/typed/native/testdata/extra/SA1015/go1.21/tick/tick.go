package tick

import (
	"time"
	tm "time"
)

func Returns() {
	for range time.Tick(time.Second) {
		break
	}
}

func Endless() {
	for range time.Tick(time.Second) {
	}
}

func Aliased() <-chan time.Time { return tm.Tick(0) }

func Closure() func() {
	return func() {
		_ = time.Tick(0)
	}
}

func EndlessClosure() {
	go func() {
		for range time.Tick(0) {
		}
	}()
}

func Generic[T any](x T) T {
	_ = time.Tick(0)
	return x
}

type R[T any] struct{ v T }

func (r R[T]) Method() T {
	<-time.Tick(0)
	return r.v
}

func Panics() {
	_ = time.Tick(0)
	panic("never returns")
}

func Value() func(time.Duration) <-chan time.Time { return time.Tick }

var Global = time.Tick(0)
