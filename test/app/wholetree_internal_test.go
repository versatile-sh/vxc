package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/test/cost"
	"github.com/versatile-sh/vxc/test/spawntrace"
)

func TestTheFolderOfTheCallerIsLeftOutOnlyWhereATraceSawNothingOfIt(t *testing.T) {
	root := resolveLinks(t.TempDir())
	own := filepath.Join(root, ".vtc")
	w := &wholeTree{root: root, own: own, apart: &wholeTree{root: root}, keys: map[string]cache.Key{"p": {1}}}
	saw := func(paths ...string) string {
		tr := &spawntrace.Trace{Complete: true, Stops: 1}
		for _, p := range paths {
			tr.Reads = append(tr.Reads, spawntrace.Read{Op: "stat", Path: p})
		}
		var e cost.Entry
		w.record("p", cost.Entry{Unread: own}, &e, tr, true)
		return e.Unread
	}
	for name, c := range map[string]struct {
		e     cost.Entry
		apart bool
	}{
		"a trace that saw nothing of it":      {cost.Entry{Unread: saw(root+"/a", root+"/.vtc2/x")}, true},
		"a trace that read a file below it":   {cost.Entry{Unread: saw(own + "/runs/1.json")}, false},
		"a trace that asked for it":           {cost.Entry{Unread: saw(own)}, false},
		"a record that does not say":          {cost.Entry{Stops: 9}, false},
		"a record made for another folder":    {cost.Entry{Unread: root + "/.other"}, false},
		"a record made for a folder above it": {cost.Entry{Unread: root}, false},
	} {
		if got := w.of(c.e) == w.apart; got != c.apart {
			t.Errorf("%s: left out %v, want %v", name, got, c.apart)
		}
	}
	if err := os.Symlink(t.TempDir(), filepath.Join(root, "away")); err != nil {
		t.Fatal(err)
	}
	for dir, want := range map[string]string{"": "", ".vtc": "", own: own, root: "", filepath.Dir(root): "", t.TempDir(): "", filepath.Join(root, "away"): "", filepath.Join(root, "..", filepath.Base(root), ".vtc"): own} {
		if got := ownFolder(root, dir); got != want {
			t.Errorf("%q: %q, want %q", dir, got, want)
		}
	}
}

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
