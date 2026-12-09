package app

import "testing"

func TestAfterFirstStartsNothingUntilCalledAndOnlyOnce(t *testing.T) {
	started := make(chan struct{}, 4)
	f := afterFirst(func() { started <- struct{}{} })
	if len(started) != 0 {
		t.Fatal("the tool build must not start before the first test binary is ready")
	}
	f()
	f()
	<-started
	f()
	if len(started) != 0 {
		t.Fatal("the tool build must start once")
	}
}
