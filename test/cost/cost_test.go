package cost_test

import (
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/test/cost"
)

func TestBookRoundTripAndShare(t *testing.T) {
	dir := t.TempDir()
	b := cost.Open(dir, "/repo")
	b.Record("a", cost.Entry{Seconds: 3, RSSKiB: 100})
	b.Record("b", cost.Entry{Seconds: 1, RSSKiB: 50})
	if err := b.Save(); err != nil {
		t.Fatal(err)
	}
	again := cost.Open(dir, "/repo")
	sel, total, known := again.Share([]string{"a", "x"}, []string{"a", "b", "x"})
	if sel != 3 || total != 4 || known != 2 {
		t.Fatalf("share %v %v %v", sel, total, known)
	}
	if other := cost.Open(dir, "/other"); len(other.Entries) != 0 {
		t.Fatal("books are per repository")
	}
}

func TestScheduleOrderWorkersAndBudget(t *testing.T) {
	b := cost.Open(t.TempDir(), "/repo")
	b.Record("short", cost.Entry{Seconds: 1, RSSKiB: 600})
	b.Record("long", cost.Entry{Seconds: 9, RSSKiB: 600})
	b.Record("mid", cost.Entry{Seconds: 5, RSSKiB: 600})
	jobs := []string{"short", "long", "unknown", "mid"}
	var order []string
	b.Schedule(jobs, 1, 0, func(i int) { order = append(order, jobs[i]) })
	if !slices.Equal(order, []string{"unknown", "long", "mid", "short"}) {
		t.Fatalf("order %v", order)
	}
	var mu sync.Mutex
	running, peak := 0, 0
	b.Schedule(jobs, 4, 1000, func(int) {
		mu.Lock()
		running++
		peak = max(peak, running)
		mu.Unlock()
		time.Sleep(20 * time.Millisecond)
		mu.Lock()
		running--
		mu.Unlock()
	})
	if peak != 2 {
		t.Fatalf("with a 1000 KiB budget and 600 KiB jobs only the unknown one may run beside another: peak %d", peak)
	}
}

func TestShardIsBalancedDisjointAndComplete(t *testing.T) {
	b := cost.Open("", "/repo")
	for p, s := range map[string]float64{"a": 10, "b": 6, "c": 5, "d": 4, "e": 1} {
		b.Record(p, cost.Entry{Seconds: s})
	}
	pkgs := []string{"a", "b", "c", "d", "e", "new"}
	var all []string
	for i := 1; i <= 2; i++ {
		all = append(all, b.Shard(pkgs, i, 2)...)
	}
	slices.Sort(all)
	if !slices.Equal(all, pkgs) {
		t.Fatalf("shards cover %v", all)
	}
	if got := b.Shard(pkgs, 1, 2); !slices.Equal(got, []string{"a", "c", "e"}) {
		t.Fatalf("shard 1 %v (longest first: a, then c and e; b, d and the unknown new at the mean 5.2 go to shard 2)", got)
	}
}

func TestStreamStartsJobsAsTheyBecomeReady(t *testing.T) {
	b := cost.Open(t.TempDir(), "/repo")
	b.Record("short", cost.Entry{Seconds: 1})
	b.Record("long", cost.Entry{Seconds: 9})
	jobs := []string{"first", "short", "long"}
	ready := make(chan int)
	release := make(chan struct{})
	var order []string
	go func() {
		ready <- 0
		ready <- 1
		ready <- 2
		close(release)
		close(ready)
	}()
	b.Stream(jobs, ready, 1, 0, func(i int) {
		if i == 0 {
			<-release
		}
		order = append(order, jobs[i])
	})
	if !slices.Equal(order, []string{"first", "long", "short"}) {
		t.Fatalf("a job starts when it is ready, then the longest queued one: %v", order)
	}
}

func TestStreamReturnsWhenReadyClosesAfterTheLastJobFinished(t *testing.T) {
	b := cost.Open(t.TempDir(), "/repo")
	for range 3000 {
		ready := make(chan int)
		ran := make(chan struct{})
		go func() {
			ready <- 0
			<-ran
			close(ready)
		}()
		returned := make(chan struct{})
		go func() {
			b.Stream([]string{"a"}, ready, 1, 0, func(int) { close(ran) })
			close(returned)
		}()
		select {
		case <-returned:
		case <-time.After(2 * time.Second):
			t.Fatal("Stream blocked after ready closed with nothing running and nothing queued")
		}
	}
}

func TestCompareStartsUnknownFirstThenLongest(t *testing.T) {
	b := cost.Open(t.TempDir(), "/repo")
	b.Record("short", cost.Entry{Seconds: 1})
	b.Record("long", cost.Entry{Seconds: 9})
	order := []string{"short", "long", "unknown", "other", "mid"}
	b.Record("mid", cost.Entry{Seconds: 5})
	slices.SortStableFunc(order, b.Compare)
	if want := []string{"unknown", "other", "long", "mid", "short"}; !slices.Equal(order, want) {
		t.Fatalf("order %v, want %v", order, want)
	}
}

func TestEntryKeepsItsCPUSecondsAcrossSave(t *testing.T) {
	dir := t.TempDir()
	b := cost.Open(dir, "/repo")
	b.Record("a", cost.Entry{Seconds: 4, CPUSeconds: 0.5})
	if err := b.Save(); err != nil {
		t.Fatal(err)
	}
	if e, _ := cost.Open(dir, "/repo").Get("a"); e.CPUSeconds != 0.5 {
		t.Fatalf("entry %+v", e)
	}
}
