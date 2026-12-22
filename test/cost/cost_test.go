package cost_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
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

func TestASplitIsBalancedBySizeAndNamesItself(t *testing.T) {
	sizes := map[string]int64{"a": 10, "b": 6, "c": 5, "d": 4, "e": 1}
	split := cost.Split(sizes, 2)
	if want := map[string]int{"a": 1, "b": 2, "c": 2, "d": 1, "e": 2}; !maps.Equal(split, want) {
		t.Fatalf("split %v, want %v: largest first, each to the least loaded shard", split, want)
	}
	sum := cost.SplitSum(split, 2)
	if again := cost.SplitSum(cost.Split(maps.Clone(sizes), 2), 2); again != sum {
		t.Errorf("the same packages have the checksums %s and %s", sum, again)
	}
	for name, other := range map[string]string{
		"another number of shards": cost.SplitSum(split, 3),
		"a package more":           cost.SplitSum(cost.Split(map[string]int64{"a": 10, "b": 6, "c": 5, "d": 4, "e": 1, "f": 1}, 2), 2),
		"another division":         cost.SplitSum(cost.Split(map[string]int64{"a": 1, "b": 6, "c": 5, "d": 4, "e": 10}, 2), 2),
	} {
		if other == sum {
			t.Errorf("%s has the same checksum %s", name, sum)
		}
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

func ticking() func() time.Time {
	n := int64(0)
	return func() time.Time {
		n++
		return time.Unix(0, n)
	}
}

func TestShardsOfOneGenerationNeverSeeEachOthersRecords(t *testing.T) {
	dir := t.TempDir()
	tick := ticking()
	one := cost.OpenShard(dir, "/repo", "rev1", 1, 2).Clock(tick)
	one.Record("a", cost.Entry{Seconds: 9})
	if err := one.Save(); err != nil {
		t.Fatal(err)
	}
	two := cost.OpenShard(dir, "/repo", "rev1", 2, 2).Clock(tick)
	if _, ok := two.Get("a"); ok {
		t.Fatal("a shard read the record another shard of the same generation saved")
	}
	two.Record("b", cost.Entry{Seconds: 3})
	if err := two.Save(); err != nil {
		t.Fatal(err)
	}
	next := cost.OpenShard(dir, "/repo", "rev2", 1, 2)
	a, okA := next.Get("a")
	b, okB := next.Get("b")
	if !okA || !okB || a.Seconds != 9 || b.Seconds != 3 {
		t.Fatalf("the next generation must read both shards: a=%v/%v b=%v/%v", a, okA, b, okB)
	}
}

func TestShardSavesOnlyItsOwnRecordsToItsOwnFile(t *testing.T) {
	dir := t.TempDir()
	base := cost.Open(dir, "/repo")
	base.Record("old", cost.Entry{Seconds: 1})
	if err := base.Save(); err != nil {
		t.Fatal(err)
	}
	s := cost.OpenShard(dir, "/repo", "rev1", 1, 3)
	s.Record("mine", cost.Entry{Seconds: 2})
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob(filepath.Join(dir, "costs", "*.shard-1of3-*.json"))
	if len(files) != 1 {
		t.Fatalf("shard files %v", files)
	}
	raw, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"mine"`) || strings.Contains(string(raw), `"old"`) {
		t.Fatalf("a shard file holds only what that shard recorded: %s", raw)
	}
	merged := cost.Open(dir, "/repo")
	for _, p := range []string{"old", "mine"} {
		if _, ok := merged.Get(p); !ok {
			t.Fatalf("Open must merge the unsharded book and the shard books; missing %s", p)
		}
	}
}

func TestTheNewestRecordOfAPackageWins(t *testing.T) {
	dir := t.TempDir()
	tick := ticking()
	older := cost.OpenShard(dir, "/repo", "rev1", 1, 2).Clock(tick)
	older.Record("a", cost.Entry{Seconds: 1})
	if err := older.Save(); err != nil {
		t.Fatal(err)
	}
	newer := cost.OpenShard(dir, "/repo", "rev1", 2, 2).Clock(tick)
	newer.Record("a", cost.Entry{Seconds: 7})
	if err := newer.Save(); err != nil {
		t.Fatal(err)
	}
	if e, _ := cost.Open(dir, "/repo").Get("a"); e.Seconds != 7 {
		t.Fatalf("a = %v, want the later record", e)
	}
}

func TestAShardKeepsOnlyItsNewestGenerations(t *testing.T) {
	dir := t.TempDir()
	tick := ticking()
	for _, gen := range []string{"g1", "g2", "g3", "g4", "g5", "g6"} {
		b := cost.OpenShard(dir, "/repo", gen, 1, 2).Clock(tick)
		b.Record("a-"+gen, cost.Entry{Seconds: 1})
		if err := b.Save(); err != nil {
			t.Fatal(err)
		}
	}
	files, _ := filepath.Glob(filepath.Join(dir, "costs", "*.shard-1of2-*.json"))
	if len(files) != 4 {
		t.Fatalf("kept %d generations, want 4: %v", len(files), files)
	}
	merged := cost.Open(dir, "/repo")
	if _, ok := merged.Get("a-g6"); !ok {
		t.Fatal("the newest generation was pruned")
	}
	if _, ok := merged.Get("a-g1"); ok {
		t.Fatal("the oldest generation was kept")
	}
}

func TestALargeBookKeepsItsSaveStamp(t *testing.T) {
	dir := t.TempDir()
	b := cost.Open(dir, "/repo").Clock(ticking())
	for i := range 3000 {
		b.RecordTest("pkg", fmt.Sprintf("Test%d", i), 1, true)
	}
	if err := b.Save(); err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob(filepath.Join(dir, "costs", "*.json"))
	raw, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	want, err := json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != string(want) || !strings.HasPrefix(string(raw), `{"saved":1,`) {
		t.Fatalf("a large book must save the bytes of json.Marshal with its stamp: %.80s", raw)
	}
}

func TestTheLastSplitIsKeptWithTheBookAndJudgedByItsPromise(t *testing.T) {
	dir := t.TempDir()
	b := cost.Open(dir, "/repo")
	b.RecordCut(cost.Cut{Plain: 8, Expected: 4, Took: 7})
	if err := b.Save(); err != nil {
		t.Fatal(err)
	}
	got := cost.Open(dir, "/repo").LastCut()
	if got != (cost.Cut{Plain: 8, Expected: 4, Took: 7}) {
		t.Fatalf("read back %+v", got)
	}
	for plain, want := range map[float64]bool{8: false, 7: false, 9: false, 6: true, 10: true} {
		if got.Paid(plain) != want {
			t.Errorf("a run of %.0f s may split: %v, want %v", plain, !want, want)
		}
	}
	if !(cost.Cut{}).Paid(8) || !(cost.Cut{Plain: 8, Expected: 4, Took: 6}).Paid(8) {
		t.Error("no split yet, and one that gave half of its promise, must both be free to split")
	}
}

func TestTheTestRecordsOfASavedBookKeepTheirHistory(t *testing.T) {
	dir := t.TempDir()
	for i := range 3 {
		b := cost.OpenLazy(dir, "/repo")
		b.RecordTest("a", "TestA", float64(i), i != 1)
		if err := b.Save(); err != nil {
			t.Fatal(err)
		}
	}
	b := cost.OpenLazy(dir, "/repo")
	b.Record("b", cost.Entry{Seconds: 1})
	if err := b.Save(); err != nil {
		t.Fatal(err)
	}
	records := cost.Open(dir, "/repo").Tests
	if e := records["a TestA"]; len(records) != 1 || e.Seconds != 2 || e.Passes != 2 || e.Fails != 1 {
		t.Fatalf("records %+v, want the last time, two passes and one failure", records)
	}
	if s := cost.OpenLazy(dir, "/repo").TopLevelSeconds("a"); s["TestA"] != 2 {
		t.Fatalf("seconds %v", s)
	}
	if later := cost.OpenLater(dir, "/repo")(); !maps.Equal(later.Tests, records) {
		t.Fatalf("a book opened early holds %+v, want %+v", later.Tests, records)
	}
}
