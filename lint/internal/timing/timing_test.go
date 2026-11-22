package timing_test

import (
	"testing"
	"time"

	"github.com/versatile-sh/vxc/lint/internal/timing"
)

func TestMergeSumsByKindAndNameSlowestFirst(t *testing.T) {
	var a, b timing.Table
	a.Get("rule", "x").Add(time.Millisecond)
	b.Get("rule", "x").Add(2 * time.Millisecond)
	a.Get("phase", "parse").Add(5 * time.Millisecond)
	b.Get("rule", "y").Add(time.Microsecond)
	got := timing.Merge(&a, &b)
	want := []timing.Stat{
		{Kind: "phase", Name: "parse", Calls: 1, Time: 5 * time.Millisecond},
		{Kind: "rule", Name: "x", Calls: 2, Time: 3 * time.Millisecond},
		{Kind: "rule", Name: "y", Calls: 1, Time: time.Microsecond},
	}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("%d: got %+v, want %+v", i, got[i], want[i])
		}
	}
}
