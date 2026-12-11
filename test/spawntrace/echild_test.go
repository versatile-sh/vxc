package spawntrace

import (
	"os/exec"
	"sync"
	"sync/atomic"
	"testing"
)

func TestRunDoesNotReapAChildItsThreadStartedForSomeoneElse(t *testing.T) {
	dir := fixture(t)
	var stop atomic.Bool
	var wg sync.WaitGroup
	var bad atomic.Value
	for range 6 {
		wg.Go(func() {
			for !stop.Load() {
				if err := exec.Command("/bin/true").Run(); err != nil {
					bad.CompareAndSwap(nil, err)
					return
				}
			}
		})
	}
	for i := range 100 {
		cmd := exec.Command("sh", "-c", "cat a.txt >/dev/null")
		if _, err := traced(t, dir, cmd); err != nil {
			t.Fatalf("traced run %d: %v", i, err)
		}
		if bad.Load() != nil {
			break
		}
	}
	stop.Store(true)
	wg.Wait()
	if err := bad.Load(); err != nil {
		t.Fatalf("a child started elsewhere lost its exit status to a tracer: %v", err)
	}
}
