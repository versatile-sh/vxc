package timers

import "time"

type C struct{ t *time.Timer }

func drain(t *time.Timer, d time.Duration) {
	if !t.Reset(d) {
		<-t.C
	}
}

func field(c *C, d time.Duration) {
	func() {
		if c.t.Reset(d) {
			select {
			case <-c.t.C:
			default:
			}
		}
	}()
}

func merged(t *time.Timer, d time.Duration, other bool) {
	if !t.Reset(d) || other {
		<-t.C
	}
}

func ignored(t *time.Timer, d time.Duration) {
	ok := t.Reset(d)
	_ = ok
	t.Reset(d)
}

func otherChannel(t *time.Timer, d time.Duration, ch <-chan time.Time) {
	if !t.Reset(d) {
		<-ch
	}
}

type Clock[T any] struct {
	t *time.Timer
	v T
}

func (c *Clock[T]) Reset(d time.Duration) T {
	if !c.t.Reset(d) {
		<-c.t.C
	}
	return c.v
}

func use() {
	var c Clock[int]
	_ = c.Reset(0)
}
