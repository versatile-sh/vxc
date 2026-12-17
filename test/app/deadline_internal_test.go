package app

import (
	"testing"
	"time"
)

func TestTheGraceOfATestBinaryFollowsItsTimeout(t *testing.T) {
	for _, c := range []struct{ timeout, wait, quit time.Duration }{
		{30 * time.Second, 5 * time.Second, 90 * time.Second},
		{10 * time.Minute, time.Minute, 11 * time.Minute},
		{time.Hour, 6 * time.Minute, 66 * time.Minute},
	} {
		if w, q := waitDelay(c.timeout), quitAfter(c.timeout); w != c.wait || q != c.quit {
			t.Errorf("-timeout=%v: waits %v and quits after %v, go waits %v and quits after %v", c.timeout, w, q, c.wait, c.quit)
		}
	}
	if d := parseGoFlags([]string{"-bench=."}).deadline(); d != 0 {
		t.Errorf("benchmarks are quit after %v, go lets them run", d)
	}
}
