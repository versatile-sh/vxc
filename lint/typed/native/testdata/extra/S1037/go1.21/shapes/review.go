package shapes

import "time"

func review(d time.Duration, ch chan int) {
loop:
	for {
		select {
		case <-(time.After(d)):
			break loop
		}
	}
	for {
		select {
		case (<-time.After(d)):
			continue
		case <-ch:
		}
	}
labelled:
	select {
	case <-time.After(d):
		goto labelled
	}
	select {
	case (<-time.After(d)):
	}
	for range ch {
		select {
		case <-time.After(d):
		default:
		}
	}
}
