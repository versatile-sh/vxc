package app

import (
	"testing"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/test/cost"
)

func TestWhichRunGoesUntraced(t *testing.T) {
	source := cache.Key{1}
	w := &wholeTree{keys: map[string]cache.Key{"p": source}, before: func() (string, bool) { return "state", true }}
	for name, c := range map[string]struct {
		prior cost.Entry
		want  bool
	}{
		"no trace yet":                          {cost.Entry{Seconds: 1}, false},
		"a dear trace":                          {cost.Entry{Seconds: 1.2, Stops: 11600}, true},
		"a dear trace, the go cache was empty":  {cost.Entry{Seconds: 6.96, Stops: 17924}, true},
		"a dear trace, the machine was stalled": {cost.Entry{Seconds: 5, Stops: 11600}, true},
		"a dear trace, the last run under load": {cost.Entry{Seconds: 40, Best: 1.2, Stops: 11600}, true},
		"a very long test, one short run of it": {cost.Entry{Seconds: 60, Best: 20, Stops: 11600}, false},
		"a cheap trace":                         {cost.Entry{Seconds: 1, Stops: 2000}, false},
		"a dear trace of a very long test":      {cost.Entry{Seconds: 60, Stops: 11600}, false},
		"it leaves files":                       {cost.Entry{Seconds: 1, Stops: 11600, Leaves: true}, false},
		"a loss not long ago":                   {cost.Entry{Seconds: 1, Stops: 11600, Lost: 1}, false},
		"the same sources, so the pass is lost": {cost.Entry{Seconds: 1, Stops: 11600, Whole: source.String()}, false},
		"other sources":                         {cost.Entry{Seconds: 1, Stops: 11600, Whole: cache.Key{2}.String()}, true},
	} {
		if got := w.serves("p", c.prior); got != c.want {
			t.Errorf("%s: untraced %v, want %v", name, got, c.want)
		}
	}
	if (*wholeTree)(nil).serves("p", cost.Entry{Seconds: 1, Stops: 11600}) {
		t.Error("without a tree every run is traced")
	}
}

func TestLossesDoubleTheTracedRuns(t *testing.T) {
	var e cost.Entry
	var got []int
	for range 7 {
		lose(&e)
		got = append(got, e.Lost)
	}
	for i, want := range []int{8, 16, 32, 64, 128, 256, 256} {
		if got[i] != want {
			t.Fatalf("traced runs after each loss: %v", got)
		}
	}
}

func TestTheShortestRunStaysInTheBook(t *testing.T) {
	var w *wholeTree
	var prior cost.Entry
	for _, run := range []struct{ seconds, best float64 }{{7, 7}, {1.2, 1.2}, {40, 1.2}, {1.1, 1.1}} {
		now := cost.Entry{Seconds: run.seconds}
		if w.record("p", prior, &now, nil, true); now.Best != run.best {
			t.Fatalf("after a run of %v s the shortest is %v, want %v", run.seconds, now.Best, run.best)
		}
		prior = now
	}
}
