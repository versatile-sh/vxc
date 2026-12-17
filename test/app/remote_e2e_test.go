package app_test

import (
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/versatile-sh/vxc/kit/cache"
)

var remoteFixture = map[string]string{
	"go.mod":            "module example.com/rc\n\ngo 1.22\n",
	"a/a.go":            "package a\n\nfunc A() int { return 1 }\n",
	"a/a_test.go":       "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {\n\tif A() != 1 {\n\t\tt.Fatal(\"A\")\n\t}\n\tt.Log(\"a ran\")\n}\n",
	"b/b.go":            "package b\n\nimport \"example.com/rc/a\"\n\nfunc B() int { return a.A() + 1 }\n",
	"b/b_test.go":       "package b\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestB(t *testing.T) {\n\traw, err := os.ReadFile(\"testdata/in.txt\")\n\tif err != nil || string(raw) != \"good\\n\" || B() != 2 {\n\t\tt.Fatal(\"B\")\n\t}\n}\n\nfunc TestBSkipped(t *testing.T) { t.Skip(\"later\") }\n",
	"b/testdata/in.txt": "good\n",
	"c/c.go":            "package c\n",
	"c/c_test.go":       "package c\n\nimport \"testing\"\n\nfunc TestC(t *testing.T) {}\n\nfunc TestCFail(t *testing.T) { t.Fatal(\"c fails\") }\n",
	"d/d.go":            "package d\n",
}

var remoteArgs = []string{"-all", "./...", "--", "-v"}

type listing struct {
	cache.Store
	mu   sync.Mutex
	seen map[cache.Key]bool
}

func (l *listing) Put(k cache.Key, v []byte) error {
	l.mu.Lock()
	l.seen[k] = true
	l.mu.Unlock()
	return l.Store.Put(k, v)
}

func (l *listing) Keys() []cache.Key {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.Collect(maps.Keys(l.seen))
}

type backend struct {
	srv      *httptest.Server
	store    *listing
	mu       sync.Mutex
	hits     int
	misses   int
	puts     int
	down     atomic.Bool
	requests atomic.Int64
}

func newBackend(t *testing.T) *backend {
	t.Helper()
	b := &backend{store: &listing{Store: cache.NewMemory(), seen: map[cache.Key]bool{}}}
	inner := cache.Handler(b.store)
	b.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b.requests.Add(1)
		if b.down.Load() {
			http.Error(w, "down", http.StatusServiceUnavailable)
			return
		}
		rec := httptest.NewRecorder()
		inner.ServeHTTP(rec, r)
		b.mu.Lock()
		switch {
		case r.Method == http.MethodPut:
			b.puts++
		case rec.Code == http.StatusOK:
			b.hits++
		default:
			b.misses++
		}
		b.mu.Unlock()
		maps.Copy(w.Header(), rec.Header())
		w.WriteHeader(rec.Code)
		_, _ = io.Copy(w, rec.Body)
	}))
	t.Cleanup(b.srv.Close)
	return b
}

func (b *backend) counts() (hits, misses, puts int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.hits, b.misses, b.puts
}

func (b *backend) reset() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.hits, b.misses, b.puts = 0, 0, 0
}

func (b *backend) keys() []cache.Key { return b.store.Keys() }

type machine struct {
	dir   string
	cache string
}

func newMachine(t *testing.T) machine {
	t.Helper()
	m := machine{dir: t.TempDir(), cache: filepath.Join(t.TempDir(), "vx")}
	write(t, m.dir, remoteFixture)
	return m
}

func (m machine) run(t *testing.T, remote string, args ...string) (int, string, string) {
	t.Helper()
	pre := []string{"-cache", m.cache}
	if remote != "" {
		pre = append(pre, "-remote", remote)
	}
	return run(t, m.dir, append(pre, args...)...)
}

var durationColumn = regexp.MustCompile(`(?m)^((?:ok|FAIL)\s+\S+)\s+(?:\(cached\)|\d+\.\d+s)(.*)$`)

var testLine = regexp.MustCompile(`(?m)^(\s*--- (?:PASS|FAIL|SKIP): \S+) \(\d+\.\d+s\)$`)

func withoutTestTimes(s string) string { return testLine.ReplaceAllString(s, "$1 (DURATION)") }

func outcome(out string) []string {
	var lines []string
	for line := range strings.SplitSeq(out, "\n") {
		line = withoutTestTimes(line)
		lines = append(lines, durationColumn.ReplaceAllString(line, "$1\tDURATION$2"))
	}
	slices.Sort(lines)
	return lines
}

func mustSameOutcome(t *testing.T, label string, wantCode int, want string, gotCode int, got, errOut string) {
	t.Helper()
	if gotCode != wantCode {
		t.Fatalf("%s: exit %d, want %d; stderr %q", label, gotCode, wantCode, errOut)
	}
	if w, g := outcome(want), outcome(got); !slices.Equal(w, g) {
		t.Fatalf("%s: output differs\nwant %q\ngot  %q", label, w, g)
	}
}

func TestRemoteCacheReplaysOnASecondCleanMachineIdenticallyToGoTest(t *testing.T) {
	env(t)
	be := newBackend(t)
	first, second := newMachine(t), newMachine(t)
	wantCode, want := goTestOracle(t, first.dir, "-count=1", "-v", "./...")
	if wantCode != 1 {
		t.Fatalf("oracle exit %d, want 1", wantCode)
	}

	code1, out1, err1 := first.run(t, be.srv.URL+"/team", remoteArgs...)
	mustSameOutcome(t, "run 1 vs go test", wantCode, want, code1, out1, err1)
	if _, _, puts := be.counts(); puts == 0 {
		t.Fatalf("run 1 stored nothing in the remote; stderr %q", err1)
	}
	if got := len(be.keys()); got == 0 {
		t.Fatal("remote holds no entries after run 1")
	}

	be.reset()
	code2, out2, err2 := second.run(t, be.srv.URL+"/team", remoteArgs...)
	mustSameOutcome(t, "run 2 (empty local cache) vs go test", wantCode, want, code2, out2, err2)
	mustSameOutcome(t, "run 2 vs run 1", code1, out1, code2, out2, err2)
	hits, _, _ := be.counts()
	if len(be.keys()) < 20 {
		t.Fatalf("the remote holds %d entries: build outputs must travel through GOCACHEPROG too", len(be.keys()))
	}
	if hits == 0 {
		t.Fatalf("run 2 read nothing from the remote; stderr %q", err2)
	}
	if strings.Count(out2, "(cached)") == 0 {
		t.Fatalf("run 2 replayed no package from the remote: %q", out2)
	}
	if !strings.Contains(out2, "ok  \texample.com/rc/a\t(cached)") || !strings.Contains(out2, "ok  \texample.com/rc/b\t(cached)") {
		t.Fatalf("passing packages a and b must replay: %q", out2)
	}
	if strings.Contains(out2, "FAIL\texample.com/rc/c\t(cached)") {
		t.Fatalf("a failing package is never replayed: %q", out2)
	}
}

func TestRemoteCacheRejectsPoisonedEntriesAndRunsTheTests(t *testing.T) {
	env(t)
	be := newBackend(t)
	first, second, third := newMachine(t), newMachine(t), newMachine(t)
	wantCode, want := goTestOracle(t, first.dir, "-count=1", "-v", "./...")

	code1, out1, err1 := first.run(t, be.srv.URL+"/team", remoteArgs...)
	mustSameOutcome(t, "run 1", wantCode, want, code1, out1, err1)

	poisoned := 0
	for _, k := range be.keys() {
		raw, ok, err := be.store.Get(k)
		if !ok || err != nil {
			continue
		}
		bad := slices.Clone(raw)
		bad[len(bad)-1] ^= 0xff
		if err := be.store.Put(k, bad); err != nil {
			t.Fatal(err)
		}
		poisoned++
	}
	if poisoned == 0 {
		t.Fatal("nothing to poison")
	}

	code2, out2, err2 := second.run(t, be.srv.URL+"/team", remoteArgs...)
	mustSameOutcome(t, "run over a poisoned remote vs go test", wantCode, want, code2, out2, err2)
	if strings.Contains(out2, "(cached)") {
		t.Fatalf("a poisoned entry was replayed: %q", out2)
	}

	for _, k := range be.keys() {
		if err := be.store.Put(k, []byte("short")); err != nil {
			t.Fatal(err)
		}
	}
	code3, out3, err3 := third.run(t, be.srv.URL+"/team", remoteArgs...)
	mustSameOutcome(t, "run over a truncated remote vs go test", wantCode, want, code3, out3, err3)
	if strings.Contains(out3, "(cached)") {
		t.Fatalf("a truncated entry was replayed: %q", out3)
	}
}

func TestRemoteCacheOutageDegradesToLocalWithTheSameResults(t *testing.T) {
	env(t)
	be := newBackend(t)
	be.down.Store(true)
	m := newMachine(t)
	wantCode, want := goTestOracle(t, m.dir, "-count=1", "-v", "./...")

	code, out, errOut := m.run(t, be.srv.URL+"/team", remoteArgs...)
	mustSameOutcome(t, "run with the remote down vs go test", wantCode, want, code, out, errOut)
	if n := be.requests.Load(); n > 8 {
		t.Fatalf("a down remote was asked %d times; it must stop after the first failures", n)
	}

	code, out, errOut = m.run(t, be.srv.URL+"/team", remoteArgs...)
	mustSameOutcome(t, "second run with the remote down", wantCode, want, code, out, errOut)
	if !strings.Contains(out, "ok  \texample.com/rc/a\t(cached)") {
		t.Fatalf("the local cache must still serve while the remote is down: %q", out)
	}
}

func TestReadOnlyRemoteIsReadAndNeverWritten(t *testing.T) {
	env(t)
	be := newBackend(t)
	first, second := newMachine(t), newMachine(t)
	if code, _, errOut := first.run(t, be.srv.URL+"/team", remoteArgs...); code != 1 {
		t.Fatalf("seed run exit %d: %q", code, errOut)
	}
	before := len(be.keys())
	t.Setenv(cache.ReadOnlyEnv, "1")
	code, out, errOut := second.run(t, be.srv.URL+"/team", remoteArgs...)
	if code != 1 || !strings.Contains(out, "ok  \texample.com/rc/a\t(cached)") {
		t.Fatalf("read-only client must replay: code %d out %q err %q", code, out, errOut)
	}
	if after := len(be.keys()); after != before {
		t.Fatalf("a read-only client wrote the remote: %d entries became %d", before, after)
	}
}

func TestRemoteCacheRejectsEntriesStoredUnderAnotherKey(t *testing.T) {
	env(t)
	be := newBackend(t)
	first, second := newMachine(t), newMachine(t)
	wantCode, want := goTestOracle(t, first.dir, "-count=1", "-v", "./...")
	code1, out1, err1 := first.run(t, be.srv.URL+"/team", remoteArgs...)
	mustSameOutcome(t, "run 1", wantCode, want, code1, out1, err1)

	keys := be.keys()
	slices.SortFunc(keys, func(a, b cache.Key) int { return strings.Compare(a.String(), b.String()) })
	vals := make([][]byte, len(keys))
	for i, k := range keys {
		raw, ok, err := be.store.Get(k)
		if !ok || err != nil {
			t.Fatalf("entry %s: ok=%v err=%v", k, ok, err)
		}
		vals[i] = raw
	}
	for i, k := range keys {
		if err := be.store.Put(k, vals[(i+1)%len(vals)]); err != nil {
			t.Fatal(err)
		}
	}

	code2, out2, err2 := second.run(t, be.srv.URL+"/team", remoteArgs...)
	mustSameOutcome(t, "run over a remote whose entries sit under other keys", wantCode, want, code2, out2, err2)
	if strings.Contains(out2, "(cached)") {
		t.Fatalf("an entry stored under another key was replayed: %q", out2)
	}
}
