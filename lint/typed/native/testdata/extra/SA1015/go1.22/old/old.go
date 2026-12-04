package old

import "time"

func Leak() { _ = time.Tick(0) }

func Inside() {
	f := func() { <-time.Tick(0) }
	f()
}
