package typed

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestBudgetAdmitsWhatFitsAndAlwaysOne(t *testing.T) {
	b := newBudget(10)
	b.acquire(6)
	var second atomic.Bool
	done := make(chan struct{})
	go func() {
		b.acquire(6)
		second.Store(true)
		b.release(6)
		close(done)
	}()
	time.Sleep(50 * time.Millisecond)
	if second.Load() {
		t.Fatal("a second package was admitted over the budget")
	}
	b.release(6)
	<-done
	b.acquire(100)
	b.release(100)
	if newBudget(0) != nil {
		t.Fatal("a zero budget must mean no cap")
	}
}
