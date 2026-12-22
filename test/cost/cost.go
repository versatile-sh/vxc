// Package cost records what each package's test run cost (seconds and peak memory) and schedules runs with it:
// longest first, within a worker count and a memory budget.
package cost

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/versatile-sh/vxc/test/recovery"
)

// Entry is the last measured run of one package: wall and CPU seconds, peak KiB, failure keys (also CrowdedKey), NoCut once it failed split and passed whole, and for a
// setuid binary under the spawn tracer, Privileged and the runs since then that went untraced (Untraced).
type Entry struct {
	Seconds     float64 `json:"seconds"`
	CPUSeconds  float64 `json:"cpu_seconds,omitempty"`
	RSSKiB      int64   `json:"rss_kib"`
	FailedKey   string  `json:"failed_key,omitempty"`
	SplitFailed bool    `json:"split_failed,omitempty"`
	NoCut       bool    `json:"no_cut,omitempty"`
	CrowdedKey  string  `json:"crowded_key,omitempty"`
	Privileged  bool    `json:"privileged,omitempty"`
	Untraced    int     `json:"untraced,omitempty"`
	Stops       int     `json:"stops,omitempty"`
	Best        float64 `json:"best,omitempty"`
	Whole       string  `json:"whole,omitempty"`
	Lost        int     `json:"lost,omitempty"`
	Losses      int     `json:"losses,omitempty"`
	Leaves      bool    `json:"leaves,omitempty"`
	Unread      string  `json:"unread,omitempty"`
	// Rewrites names the paths whose change during a passing run kept its result from being stored.
	Rewrites []string `json:"rewrites,omitempty"`
}

// Cut is the last run that split packages: the seconds the tests were expected to take with none and with them split, and took.
type Cut struct {
	Plain    float64 `json:"plain"`
	Expected float64 `json:"expected"`
	Took     float64 `json:"took"`
}

// Paid reports whether a run expected to take plain seconds may split again: the last split gave at least half of what it promised, or plain
// is by now 15 % away from what it was.
func (c Cut) Paid(plain float64) bool {
	return c.Plain <= 0 || c.Took <= (c.Plain+c.Expected)/2 || plain < 0.85*c.Plain || plain > 1.15*c.Plain
}

// LastCut returns the last run that split packages.
func (b *Book) LastCut() Cut {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.Cut
}

// RecordCut sets the last run that split packages.
func (b *Book) RecordCut(c Cut) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.Cut = c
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
	path     string
	mu       sync.Mutex
	Saved    int64 `json:"saved,omitempty"`
	now      func() time.Time
	gen      string
	sharded  bool
	shard    string
	recorded map[string]bool
	pending  []json.RawMessage
	Cut      Cut                  `json:"cut,omitzero"`
	Entries  map[string]Entry     `json:"entries"`
	Tests    map[string]TestEntry `json:"tests"`
}

type file struct {
	Saved   int64                `json:"saved,omitempty"`
	Gen     string               `json:"gen,omitempty"`
	Cut     Cut                  `json:"cut,omitzero"`
	Entries map[string]Entry     `json:"entries"`
	Tests   map[string]TestEntry `json:"tests"`
}

type storedFile struct {
	Saved   int64            `json:"saved,omitempty"`
	Gen     string           `json:"gen,omitempty"`
	Cut     Cut              `json:"cut,omitzero"`
	Entries map[string]Entry `json:"entries"`
	Tests   json.RawMessage  `json:"tests"`
	decoded map[string]TestEntry
}

func (b *Book) decodeTests() {
	for _, raw := range b.pending {
		var tests map[string]TestEntry
		if json.Unmarshal(raw, &tests) == nil {
			maps.Copy(b.Tests, tests)
		}
	}
	b.pending = nil
}

func bookBase(dir, root string) string {
	sum := sha256.Sum256([]byte(root))
	return filepath.Join(dir, "costs", hex.EncodeToString(sum[:]))
}

func readFile(path string, lazy bool) (storedFile, bool) {
	raw, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return storedFile{}, false
	}
	if lazy {
		var f storedFile
		if json.Unmarshal(raw, &f) != nil {
			return storedFile{}, false
		}
		return f, true
	}
	var f file
	if json.Unmarshal(raw, &f) != nil {
		return storedFile{}, false
	}
	return storedFile{Saved: f.Saved, Gen: f.Gen, Cut: f.Cut, Entries: f.Entries, decoded: f.Tests}, true
}

func newBook(files []storedFile) *Book {
	slices.SortStableFunc(files, func(a, b storedFile) int {
		switch {
		case a.Saved < b.Saved:
			return -1
		case a.Saved > b.Saved:
			return 1
		}
		return 0
	})
	b := &Book{Entries: map[string]Entry{}, Tests: map[string]TestEntry{}, recorded: map[string]bool{}}
	for _, f := range files {
		maps.Copy(b.Entries, f.Entries)
		maps.Copy(b.Tests, f.decoded)
		if len(f.Tests) > 0 {
			b.pending = append(b.pending, f.Tests)
		}
		if f.Cut != (Cut{}) {
			b.Cut = f.Cut
		}
	}
	return b
}

// Later starts open at once and returns a function that waits for its book, so the read overlaps the work before the
// first use; every call returns the same book.
func Later(open func() *Book) func() *Book {
	done := make(chan struct{})
	var b *Book
	var guard recovery.Guard
	go func() {
		defer guard.Done(func() { close(done) })
		b = open()
	}()
	return func() *Book {
		<-done
		guard.Rethrow()
		return b
	}
}

// OpenLater starts reading the book of the repository at root from dir at once; see Later.
func OpenLater(dir, root string) func() *Book {
	return Later(func() *Book { return Open(dir, root) })
}

// Open reads the book of the repository at root from dir, unsharded and shard books merged, the newest record of a
// package winning; a missing or unreadable book is empty, and with no dir the book lives in memory.
func Open(dir, root string) *Book {
	return open(dir, root, false)
}

// OpenLazy is Open for a caller that uses only the methods of the book: Tests stays empty until one of them needs it.
func OpenLazy(dir, root string) *Book { return open(dir, root, true) }

func open(dir, root string, lazy bool) *Book {
	if dir == "" {
		return newBook(nil)
	}
	base := bookBase(dir, root)
	var files []storedFile
	if f, ok := readFile(base+".json", lazy); ok {
		files = append(files, f)
	}
	shards, _ := filepath.Glob(base + ".shard-*.json")
	for _, p := range shards {
		if f, ok := readFile(p, lazy); ok {
			files = append(files, f)
		}
	}
	b := newBook(files)
	b.path = base + ".json"
	return b
}

// OpenShard reads the book for shard i of n of generation gen, such as a revision, without what shards of gen saved;
// Save writes this shard's own records to a file of its own, so shards that run at once never overwrite each other.
func OpenShard(dir, root, gen string, i, n int) *Book {
	if dir == "" {
		return newBook(nil)
	}
	base := bookBase(dir, root)
	var files []storedFile
	if f, ok := readFile(base+".json", false); ok {
		files = append(files, f)
	}
	shards, _ := filepath.Glob(base + ".shard-*.json")
	for _, p := range shards {
		if f, ok := readFile(p, false); ok && f.Gen != gen {
			files = append(files, f)
		}
	}
	b := newBook(files)
	sum := sha256.Sum256([]byte(gen))
	b.shard = fmt.Sprintf("%s.shard-%dof%d", base, i, n)
	b.path = b.shard + "-" + hex.EncodeToString(sum[:6]) + ".json"
	b.gen, b.sharded = gen, true
	return b
}

const keptGenerations = 4

// Clock sets the clock that orders saved books, so the newest record of a package wins on read; without one, records
// of one package in two books are ordered arbitrarily.
func (b *Book) Clock(now func() time.Time) *Book {
	b.now = now
	return b
}

func (b *Book) stamp() int64 {
	if b.now == nil {
		return 0
	}
	return b.now().UnixNano()
}

// Record sets the entry of pkg.
func (b *Book) Record(pkg string, e Entry) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.Entries[pkg] = e
	b.recorded["e "+pkg] = true
}

// RecordTest adds one run of test in pkg: its seconds and whether it passed.
func (b *Book) RecordTest(pkg, test string, seconds float64, passed bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.decodeTests()
	e := b.Tests[pkg+" "+test]
	e.Seconds = seconds
	if passed {
		e.Passes++
	} else {
		e.Fails++
	}
	b.Tests[pkg+" "+test] = e
	b.recorded["t "+pkg+" "+test] = true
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
	b.decodeTests()
	var raw []byte
	var err error
	if b.sharded {
		out := file{Saved: b.stamp(), Gen: b.gen, Entries: map[string]Entry{}, Tests: map[string]TestEntry{}}
		for k := range b.recorded {
			if pkg, ok := strings.CutPrefix(k, "e "); ok {
				out.Entries[pkg] = b.Entries[pkg]
			} else if t, ok := strings.CutPrefix(k, "t "); ok {
				out.Tests[t] = b.Tests[t]
			}
		}
		raw, err = json.Marshal(out)
	} else {
		b.Saved = b.stamp()
		raw, err = b.encode()
	}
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
	if err := os.Rename(tmp.Name(), b.path); err != nil {
		return err
	}
	if b.sharded {
		b.prune()
	}
	return nil
}

func (b *Book) prune() {
	old, _ := filepath.Glob(b.shard + "-*.json")
	type aged struct {
		path  string
		saved int64
	}
	var files []aged
	for _, p := range old {
		if f, ok := readFile(p, false); ok && p != b.path {
			files = append(files, aged{p, f.Saved})
		}
	}
	slices.SortFunc(files, func(x, y aged) int { return cmp.Compare(y.saved, x.saved) })
	for _, f := range files[min(keptGenerations-1, len(files)):] {
		_ = os.Remove(f.path)
	}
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
	var wg recovery.Group
	wg.Spawn(func() {
		entries, errs[len(parts)] = json.Marshal(b.Entries)
	})
	for i := range parts {
		wg.Spawn(func() {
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
	out := []byte("{")
	if b.Saved != 0 {
		out = append(out, `"saved":`+strconv.FormatInt(b.Saved, 10)+","...)
	}
	if b.Cut != (Cut{}) {
		last, err := json.Marshal(b.Cut)
		if err != nil {
			return nil, err
		}
		out = append(append(append(out, `"cut":`...), last...), ',')
	}
	out = append(append(out, `"entries":`...), entries...)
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
	Within(b.Jobs(jobs), ready, Limits{Workers: workers, MemoryKiB: budgetKiB}, func(i int, _ *Turn) bool {
		run(i)
		return false
	})
}

// Compare orders two packages for starting: a package without a record first, as it may be the longest, then the
// longer recorded run; equal ones compare 0.
func (b *Book) Compare(x, y string) int {
	jobs := b.Jobs([]string{x, y})
	return compareJobs(jobs[0], jobs[1])
}

func compareJobs(x, y Job) int {
	switch {
	case x.Known != y.Known && !x.Known:
		return -1
	case x.Known != y.Known:
		return 1
	case x.Seconds > y.Seconds:
		return -1
	case x.Seconds < y.Seconds:
		return 1
	}
	return 0
}

// Split gives every package a shard from 1 to n by the sizes alone, so that machines that see the same packages agree: largest first,
// ties by name, each to the least loaded shard, ties to the lower one.
func Split(sizes map[string]int64, n int) map[string]int {
	order := slices.SortedFunc(maps.Keys(sizes), func(x, y string) int {
		return cmp.Or(cmp.Compare(sizes[y], sizes[x]), strings.Compare(x, y))
	})
	load, out := make([]int64, n), make(map[string]int, len(sizes))
	for _, p := range order {
		k := slices.Index(load, slices.Min(load))
		load[k] += sizes[p]
		out[p] = k + 1
	}
	return out
}

// SplitSum is a short checksum of a split into n shards; two shards that print the same one divided the same packages alike.
func SplitSum(split map[string]int, n int) string {
	h := sha256.New()
	fmt.Fprintf(h, "%d\n", n)
	for _, p := range slices.Sorted(maps.Keys(split)) {
		fmt.Fprintf(h, "%s %d\n", p, split[p])
	}
	return hex.EncodeToString(h.Sum(nil)[:6])
}

// TopLevelSeconds returns the last wall seconds of every top-level test recorded for pkg.
func (b *Book) TopLevelSeconds(pkg string) map[string]float64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := map[string]float64{}
	b.decodeTests()
	for k, e := range b.Tests {
		if name, ok := strings.CutPrefix(k, pkg+" "); ok && !strings.Contains(name, "/") {
			out[name] = e.Seconds
		}
	}
	return out
}
