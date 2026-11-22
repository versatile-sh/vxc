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

// Entry is the last measured run of one package: wall seconds and peak resident memory in KiB.
type Entry struct {
	Seconds float64 `json:"seconds"`
	RSSKiB  int64   `json:"rss_kib"`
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
	raw, err := json.Marshal(b)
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
	order := make([]int, len(jobs))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(x, y int) int {
		ex, okx := b.Get(jobs[x])
		ey, oky := b.Get(jobs[y])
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
	})
	var mu sync.Mutex
	cond := sync.NewCond(&mu)
	running, used := 0, int64(0)
	var wg sync.WaitGroup
	for _, i := range order {
		e, _ := b.Get(jobs[i])
		mu.Lock()
		for running >= workers || budgetKiB > 0 && running > 0 && used+e.RSSKiB > budgetKiB {
			cond.Wait()
		}
		running++
		used += e.RSSKiB
		mu.Unlock()
		wg.Go(func() {
			defer func() {
				mu.Lock()
				running--
				used -= e.RSSKiB
				cond.Broadcast()
				mu.Unlock()
			}()
			run(i)
		})
	}
	wg.Wait()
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
