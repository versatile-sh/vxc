// Package cost records what each package's test run cost (seconds and peak memory) and schedules runs with it:
// longest first, within a worker count and a memory budget.
package cost

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

// Entry is the last measured run of one package: wall and CPU seconds, peak resident KiB, the source key of a failed run,
// whether a split run failed and, for a package that ran a setuid binary under the spawn tracer, Privileged.
type Entry struct {
	Seconds     float64 `json:"seconds"`
	CPUSeconds  float64 `json:"cpu_seconds,omitempty"`
	RSSKiB      int64   `json:"rss_kib"`
	FailedKey   string  `json:"failed_key,omitempty"`
	SplitFailed bool    `json:"split_failed,omitempty"`
	Privileged  bool    `json:"privileged,omitempty"`
}

// TestEntry is what the runs of one test recorded: the last wall seconds and how many runs passed and failed.
type TestEntry struct {
	Seconds float64 `json:"seconds"`
	Passes  int     `json:"passes"`
	Fails   int     `json:"fails"`
}

// Book holds the entries of one repository, per package and per test (package and test name joined by a space),
// read from and saved to a file under the cache directory.
type Book struct {
	path    string
	mu      sync.Mutex
	Entries map[string]Entry     `json:"entries"`
	Tests   map[string]TestEntry `json:"tests"`
}

// Open reads the book of the repository at root from dir; a missing or unreadable book is empty, and with no dir
// the book lives in memory only.
func Open(dir, root string) *Book {
	if dir == "" {
		return &Book{Entries: map[string]Entry{}, Tests: map[string]TestEntry{}}
	}
	sum := sha256.Sum256([]byte(root))
	b := &Book{path: filepath.Join(dir, "costs", hex.EncodeToString(sum[:])+".json"), Entries: map[string]Entry{}}
	if raw, err := os.ReadFile(b.path); err == nil {
		_ = json.Unmarshal(raw, b)
	}
	if b.Entries == nil {
		b.Entries = map[string]Entry{}
	}
	if b.Tests == nil {
		b.Tests = map[string]TestEntry{}
	}
	return b
}

// OpenLater starts reading the book of the repository at root from dir at once and returns a function that waits for
// it, so the read overlaps the work before the first use; every call returns the same book.
func OpenLater(dir, root string) func() *Book {
	done := make(chan struct{})
	var b *Book
	go func() {
		defer close(done)
		b = Open(dir, root)
	}()
	return func() *Book {
		<-done
		return b
	}
}

// Record sets the entry of pkg.
func (b *Book) Record(pkg string, e Entry) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.Entries[pkg] = e
}

// RecordTest adds one run of test in pkg: its seconds and whether it passed.
func (b *Book) RecordTest(pkg, test string, seconds float64, passed bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	e := b.Tests[pkg+" "+test]
	e.Seconds = seconds
	if passed {
		e.Passes++
	} else {
		e.Fails++
	}
	b.Tests[pkg+" "+test] = e
}

// Failing returns the source key of the last run of every package whose last run failed.
func (b *Book) Failing() map[string]string {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := map[string]string{}
	for pkg, e := range b.Entries {
		if e.FailedKey != "" {
			out[pkg] = e.FailedKey
		}
	}
	return out
}

// Get returns the entry of pkg.
func (b *Book) Get(pkg string) (Entry, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	e, ok := b.Entries[pkg]
	return e, ok
}

// Save writes the book by rename, so a concurrent reader never sees a partial file.
func (b *Book) Save() error {
	if b.path == "" {
		return nil
	}
	b.mu.Lock()
	raw, err := b.encode()
	b.mu.Unlock()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(b.path), 0o750); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(b.path), ".tmp-*")
	if err != nil {
		return err
	}
	_, werr := tmp.Write(raw)
	if cerr := tmp.Close(); werr == nil {
		werr = cerr
	}
	if werr != nil {
		return errors.Join(werr, os.Remove(tmp.Name()))
	}
	return os.Rename(tmp.Name(), b.path)
}

const encodeChunk = 512

func (b *Book) encode() ([]byte, error) {
	if len(b.Tests) < 2*encodeChunk {
		return json.Marshal(b)
	}
	keys := make([]string, 0, len(b.Tests))
	for k := range b.Tests {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	parts := make([][]byte, (len(keys)+encodeChunk-1)/encodeChunk)
	errs := make([]error, len(parts)+1)
	var entries []byte
	var wg sync.WaitGroup
	wg.Go(func() { entries, errs[len(parts)] = json.Marshal(b.Entries) })
	for i := range parts {
		wg.Go(func() {
			slice := keys[i*encodeChunk : min((i+1)*encodeChunk, len(keys))]
			part := make(map[string]TestEntry, len(slice))
			for _, k := range slice {
				part[k] = b.Tests[k]
			}
			parts[i], errs[i] = json.Marshal(part)
		})
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	out := append([]byte(`{"entries":`), entries...)
	out = append(out, `,"tests":{`...)
	for i, p := range parts {
		if i > 0 {
			out = append(out, ',')
		}
		out = append(out, p[1:len(p)-1]...)
	}
	return append(out, "}}"...), nil
}

// Share is the recorded seconds of the selected packages and of all, and how many of all have a record.
func (b *Book) Share(selected, all []string) (sel, total float64, known int) {
	in := map[string]bool{}
	for _, p := range selected {
		in[p] = true
	}
	for _, p := range all {
		e, ok := b.Get(p)
		if !ok {
			continue
		}
		known++
		total += e.Seconds
		if in[p] {
			sel += e.Seconds
		}
	}
	return sel, total, known
}

// Schedule runs run(i) for every job, at most workers at once and, while anything runs, within budgetKiB of the
// recorded peak memory (0: no budget); jobs start longest recorded run first, unknown ones before them.
func (b *Book) Schedule(jobs []string, workers int, budgetKiB int64, run func(i int)) {
	ready := make(chan int, len(jobs))
	for i := range jobs {
		ready <- i
	}
	close(ready)
	b.Stream(jobs, ready, workers, budgetKiB, run)
}

// Stream is Schedule for jobs that become ready over time: each index received from ready joins the queue, and a
// free worker takes the queued job Schedule would start first; it returns once ready is closed and every job ran.
func (b *Book) Stream(jobs []string, ready <-chan int, workers int, budgetKiB int64, run func(i int)) {
	var queue []int
	finished := make(chan int64)
	running, used := 0, int64(0)
	for ready != nil || len(queue) > 0 || running > 0 {
		for drained := false; ready != nil && !drained; {
			select {
			case i, ok := <-ready:
				if !ok {
					ready = nil
					break
				}
				queue = append(queue, i)
			default:
				drained = true
			}
		}
		if ready == nil && len(queue) == 0 && running == 0 {
			break
		}
		if len(queue) > 0 && running < workers {
			k := b.first(jobs, queue)
			e, _ := b.Get(jobs[queue[k]])
			if budgetKiB <= 0 || running == 0 || used+e.RSSKiB <= budgetKiB {
				i := queue[k]
				queue = slices.Delete(queue, k, k+1)
				running++
				used += e.RSSKiB
				go func() {
					defer func() { finished <- e.RSSKiB }()
					run(i)
				}()
				continue
			}
		}
		select {
		case i, ok := <-ready:
			if !ok {
				ready = nil
				continue
			}
			queue = append(queue, i)
		case rss := <-finished:
			running--
			used -= rss
		}
	}
}

func (b *Book) first(jobs []string, queue []int) int {
	best := 0
	for k := 1; k < len(queue); k++ {
		if b.before(jobs[queue[k]], jobs[queue[best]]) || !b.before(jobs[queue[best]], jobs[queue[k]]) && queue[k] < queue[best] {
			best = k
		}
	}
	return best
}

func (b *Book) before(x, y string) bool {
	return b.Compare(x, y) < 0
}

// Compare orders two packages for starting: a package without a record first, as it may be the longest, then the
// longer recorded run; equal ones compare 0.
func (b *Book) Compare(x, y string) int {
	ex, okx := b.Get(x)
	ey, oky := b.Get(y)
	switch {
	case okx != oky && !okx:
		return -1
	case okx != oky:
		return 1
	case ex.Seconds > ey.Seconds:
		return -1
	case ex.Seconds < ey.Seconds:
		return 1
	}
	return 0
}

// Shard returns the packages of shard i of n (1-based): longest recorded run first, each to the least loaded shard,
// ties to the lower shard; a package without a record weighs the mean of the recorded ones, or 1 s.
func (b *Book) Shard(pkgs []string, i, n int) []string {
	weight := map[string]float64{}
	var sum float64
	var known int
	for _, p := range pkgs {
		if e, ok := b.Get(p); ok {
			weight[p] = e.Seconds
			sum += e.Seconds
			known++
		}
	}
	mean := 1.0
	if known > 0 && sum > 0 {
		mean = sum / float64(known)
	}
	order := slices.Clone(pkgs)
	w := func(p string) float64 {
		if v, ok := weight[p]; ok {
			return v
		}
		return mean
	}
	slices.SortStableFunc(order, func(x, y string) int {
		switch wx, wy := w(x), w(y); {
		case wx > wy:
			return -1
		case wx < wy:
			return 1
		}
		return strings.Compare(x, y)
	})
	load := make([]float64, n)
	var out []string
	for _, p := range order {
		k := slices.Index(load, slices.Min(load))
		load[k] += w(p)
		if k == i-1 {
			out = append(out, p)
		}
	}
	slices.Sort(out)
	return out
}

// TopLevelSeconds returns the last wall seconds of every top-level test recorded for pkg.
func (b *Book) TopLevelSeconds(pkg string) map[string]float64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := map[string]float64{}
	for k, e := range b.Tests {
		if name, ok := strings.CutPrefix(k, pkg+" "); ok && !strings.Contains(name, "/") {
			out[name] = e.Seconds
		}
	}
	return out
}
