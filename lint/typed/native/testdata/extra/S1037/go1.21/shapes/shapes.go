package shapes

import (
	"time"
	tm "time"

	fake "example.com/time"
)

func work() {}

func sleeps(d time.Duration, ch chan int, timer *time.Timer) {
	select {
	case <-time.After(d):
	}
	select {
	case <-time.After(d):
		work()
	}
	select {
	case <-(time.After(d)):
	}
	select {
	case (<-time.After(d)):
	}
	select {
	case <-(time.After)(d):
	}
	select {
	case <-time.After((d)):
	}
	select {
	case <-tm.After(d):
	}
	select {
	case v := <-time.After(d):
		_ = v
	}
	var v time.Time
	select {
	case v = <-time.After(d):
	}
	_ = v
	select {
	case <-time.After(d):
	case <-ch:
	}
	select {
	case <-time.After(d):
	default:
	}
	select {
	default:
	}
	select {
	case <-time.Tick(d):
	}
	select {
	case <-timer.C:
	}
	select {
	case <-fake.After(1):
	}
	after := time.After
	select {
	case <-after(d):
	}
	select {
	case ch <- 1:
	}
L:
	select {
	case <-time.After(d):
		break L
	}
	for {
		select {
		case <-time.After(d):
		}
	}
}
