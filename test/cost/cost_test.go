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
