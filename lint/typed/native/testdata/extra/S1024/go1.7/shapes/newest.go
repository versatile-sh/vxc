//go:build go1.22

package shapes

import "time"

func newest(t time.Time) {
	_ = t.Sub(time.Now())
}
