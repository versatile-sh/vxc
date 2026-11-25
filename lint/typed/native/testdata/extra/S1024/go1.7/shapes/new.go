//go:build go1.8

package shapes

import "time"

func newer(t time.Time) {
	_ = t.Sub(time.Now())
}
