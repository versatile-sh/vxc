package shapes

import "time"

func old(t time.Time) {
	_ = t.Sub(time.Now())
}
