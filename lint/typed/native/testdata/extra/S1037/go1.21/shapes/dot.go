package shapes

import . "time"

func dotted(d Duration) {
	select {
	case <-After(d):
	}
}
