package shapes

import "time"

//line gen.go:40
func moved(d time.Duration) {
	select {
	case <-time.After(d):
	}
}
