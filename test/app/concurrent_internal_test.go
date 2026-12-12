package app

import "testing"

func TestOverlappedIsTrueOnlyForARunThatSharedTimeWithAnother(t *testing.T) {
	var c concurrent
	first, endFirst := c.begin()
	endFirst()
	second, endSecond := c.begin()
	if c.overlapped(first) || c.overlapped(second) {
		t.Fatalf("a run that started after another ended shares no time with it: first %v second %v", c.overlapped(first), c.overlapped(second))
	}
	third, endThird := c.begin()
	if !c.overlapped(second) || !c.overlapped(third) {
		t.Fatal("two runs open at once overlap each other")
	}
	endSecond()
	endThird()
}

func TestFlushRunsEachDeferredStoreOnce(t *testing.T) {
	var c concurrent
	n := 0
	c.later(func() { n++ })
	c.later(func() { n++ })
	c.flush()
	c.flush()
	if n != 2 {
		t.Fatalf("got %d runs, want 2", n)
	}
}
