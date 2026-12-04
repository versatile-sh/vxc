package debug

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

var (
	testCounter = NewCounter("test.counter")
	testSpan    = NewSpan("test.span")
)

func environ(env map[string]string) []string {
	out := os.Environ()
	for k, v := range env {
		out = append(out, k+"="+v)
	}
	return out
}

func TestBegin(t *testing.T) {
	tests := []struct {
		name  string
		modes string
		files []string
		out   string
	}{
		{"all", "cpu,heap,allocs,trace,counters", []string{"cpu.pprof", "heap.pprof", "allocs.pprof", "trace.out", "report.json", "manifest.json"}, "test.counter"},
		{"contention", "mutex,block,counters", []string{"mutex.pprof", "block.pprof", "report.json", "manifest.json"}, "test.counter"},
		{"counters only", "counters", []string{"report.json", "manifest.json"}, "test.span"},
		{"unknown mode", "bogus,counters", []string{"report.json"}, `unknown mode "bogus"`},
		{"live without tag", "live", []string{"report.json"}, "vxc debug"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "out")
			env := map[string]string{"VXC_DEBUG": tc.modes, "VXC_DEBUG_DIR": dir, "VXC_DEBUG_ADDR": "127.0.0.1:0"}
			var out bytes.Buffer
			stop := Begin(environ(env), &out)
			testCounter.Add(3)
			testCounter.Max(9)
			testCounter.Max(4)
			end := testSpan.Start()
			time.Sleep(time.Millisecond)
			end()
			stop()
			for _, f := range tc.files {
				if st, err := os.Stat(filepath.Join(dir, f)); err != nil || st.Size() == 0 {
					t.Errorf("%s missing or empty: %v", f, err)
				}
			}
			if !strings.Contains(out.String(), tc.out) {
				t.Errorf("output lacks %q:\n%s", tc.out, out.String())
			}
			b, err := os.ReadFile(filepath.Join(dir, "report.json"))
			if err != nil {
				t.Fatal(err)
			}
			var r Report
			if err := json.Unmarshal(b, &r); err != nil {
				t.Fatal(err)
			}
			if r.GOMAXPROCS < 1 || r.WallS <= 0 || r.AllocBytes == 0 {
				t.Errorf("report incomplete: %+v", r)
			}
			if len(r.Counters) != 1 || r.Counters[0].Sum != 3 || r.Counters[0].Max != 9 {
				t.Errorf("counters = %+v", r.Counters)
			}
			if len(r.Spans) != 1 || r.Spans[0].Count != 1 || r.Spans[0].TotalS <= 0 {
				t.Errorf("spans = %+v", r.Spans)
			}
		})
	}
}

func TestBeginOffWritesNothing(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "out")
	var out bytes.Buffer
	Begin(environ(map[string]string{"VXC_DEBUG_DIR": dir}), &out)()
	if _, err := os.Stat(dir); err == nil || out.Len() != 0 {
		t.Errorf("off run touched %s or wrote %q", dir, out.String())
	}
}

func TestOffRecordsNothing(t *testing.T) {
	reset()
	testCounter.Add(5)
	testCounter.Max(5)
	testSpan.Start()()
	if len(counterRows()) != 0 || len(spanRows()) != 0 {
		t.Errorf("recorded while off: %v %v", counterRows(), spanRows())
	}
}

func TestOffAllocatesNothing(t *testing.T) {
	if n := testing.AllocsPerRun(100, func() { testCounter.Add(1); testCounter.Max(1) }); n != 0 {
		t.Errorf("Counter off allocs = %v", n)
	}
	if n := testing.AllocsPerRun(100, func() { testSpan.Start()() }); n != 0 {
		t.Errorf("Span off allocs = %v", n)
	}
	cfg := &struct{ A int }{1}
	if n := testing.AllocsPerRun(100, func() { RecordConfig("vxc.yml", cfg) }); n != 0 {
		t.Errorf("RecordConfig off allocs = %v", n)
	}
	if n := testing.AllocsPerRun(100, func() { Event("fmt.skip", "a.go", "generated") }); n != 0 {
		t.Errorf("Event off allocs = %v", n)
	}
}

func TestOffAllocationGuardTurnsRedWhenTheDebugPathRuns(t *testing.T) {
	reset()
	on.Store(true)
	defer func() { on.Store(false); reset() }()
	if n := testing.AllocsPerRun(100, func() { testSpan.Start()() }); n == 0 {
		t.Error("Span on allocates nothing: the off guard could not see a debug path that runs")
	}
	cfg := &struct{ A int }{1}
	if n := testing.AllocsPerRun(100, func() { RecordConfig("vxc.yml", cfg) }); n == 0 {
		t.Error("RecordConfig on allocates nothing: the off guard could not see a debug path that runs")
	}
	if n := testing.AllocsPerRun(100, func() { events = nil; Event("fmt.skip", "a.go", "generated") }); n == 0 {
		t.Error("Event on allocates nothing: the off guard could not see a debug path that runs")
	}
}

type lockedBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

type fakeClock struct{ ns atomic.Int64 }

func (c *fakeClock) now() time.Time          { return time.Unix(0, c.ns.Load()) }
func (c *fakeClock) advance(d time.Duration) { c.ns.Add(int64(d)) }

func TestWatchdogReportsAStalledSpanAndStaysQuietWhileProgressMoves(t *testing.T) {
	reset()
	on.Store(true)
	t.Cleanup(func() { on.Store(false); reset() })
	const stall = 80 * time.Millisecond
	var out lockedBuffer
	clock := &fakeClock{}
	ticks := make(chan time.Time)
	stop := startWatchdog(stall, &out, ticks, clock.now)
	var once sync.Once
	t.Cleanup(func() { once.Do(stop) })
	settle := func() { ticks <- time.Time{} }
	for range 10 {
		testCounter.Add(1)
		clock.advance(stall - 1)
		settle()
	}
	settle()
	if strings.Contains(out.String(), "no progress") {
		t.Fatalf("reported a stall while the counter moved:\n%s", out.String())
	}
	end := testSpan.Start()
	settle()
	settle()
	clock.advance(stall - 1)
	settle()
	settle()
	if strings.Contains(out.String(), "no progress") {
		t.Fatalf("reported a stall before the threshold:\n%s", out.String())
	}
	clock.advance(1)
	settle()
	settle()
	end()
	once.Do(stop)
	got := out.String()
	for _, want := range []string{"no progress for 80ms", "open spans: test.span x1", "goroutine "} {
		if !strings.Contains(got, want) {
			t.Errorf("watchdog output lacks %q:\n%.600s", want, got)
		}
	}
}

func goroutineText() string {
	var b bytes.Buffer
	_ = pprof.Lookup("goroutine").WriteTo(&b, 1)
	return b.String()
}

func waitWatchdog(t *testing.T, running bool) {
	t.Helper()
	for range 1000 {
		if strings.Contains(goroutineText(), "startWatchdog") == running {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("startWatchdog goroutine running=%v, want %v", !running, running)
}

func TestBeginWiresTheWatchdogAndCleansUpWithoutSleeping(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "out")
	env := map[string]string{"VXC_DEBUG": "watchdog", "VXC_DEBUG_DIR": dir, "VXC_DEBUG_STALL": "1h"}
	var out lockedBuffer
	stop := Begin(environ(env), &out)
	var once sync.Once
	t.Cleanup(func() { once.Do(stop) })
	waitWatchdog(t, true)
	once.Do(stop)
	waitWatchdog(t, false)
	got := out.String()
	if strings.Contains(got, "no progress") || os.Getenv(parentEnv) != "" {
		t.Errorf("watchdog run left a stall %q or %s=%q", got, parentEnv, os.Getenv(parentEnv))
	}
	if !strings.Contains(got, "vxc debug\n") {
		t.Errorf("watchdog run wrote no report: %q", got)
	}
}

func TestWatchdogRejectsABadStall(t *testing.T) {
	env := map[string]string{"VXC_DEBUG": "watchdog", "VXC_DEBUG_DIR": filepath.Join(t.TempDir(), "out"), "VXC_DEBUG_STALL": "soon"}
	var out lockedBuffer
	Begin(environ(env), &out)()
	if !strings.Contains(out.String(), "VXC_DEBUG_STALL") {
		t.Errorf("a bad VXC_DEBUG_STALL went unreported:\n%s", out.String())
	}
}

func TestManifestRecordsTheRunWithoutSecrets(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "out")
	env := map[string]string{"VXC_DEBUG": "counters", "VXC_DEBUG_DIR": dir}
	const secret, password, goauth = "vxc-test-secret-Q7", "vxc-test-pw-Q7", "vxc-test-goauth-Q7"
	t.Setenv("GOPROXY", "https://user:"+password+"@proxy.example/mod,direct")
	t.Setenv("GOAUTH", goauth)
	t.Setenv("VXC_API_TOKEN", secret)
	t.Setenv("HOME_SECRET", secret)
	stop := Begin(environ(env), &bytes.Buffer{})
	RecordConfig("vxc.yml", map[string]int{"max_same": 3})
	RecordConfig("vxtest flags", map[string]string{"remote": "https://u:" + password + "@cache.example/x"})
	stop()
	b, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), password) || strings.Contains(string(b), secret) || strings.Contains(string(b), goauth) {
		t.Errorf("manifest leaks a secret:\n%s", b)
	}
	var m Manifest
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	if got := m.Env["GOPROXY"]; got != "https://REDACTED@proxy.example/mod,direct" {
		t.Errorf("GOPROXY = %q", got)
	}
	if len(m.Argv) == 0 || m.Cwd == "" || m.NumCPU < 1 || m.Build.GoVersion == "" || m.TreeFiles == 0 || m.TreeXXH3 == "" {
		t.Errorf("manifest incomplete: %+v", m)
	}
	var resolved map[string]int
	if !strings.Contains(string(m.Config[1].Resolved), "https://REDACTED@cache.example/x") {
		t.Errorf("config credential not redacted: %s", m.Config[1].Resolved)
	}
	if len(m.Config) != 2 || m.Config[0].Source != "vxc.yml" || json.Unmarshal(m.Config[0].Resolved, &resolved) != nil || resolved["max_same"] != 3 {
		t.Errorf("config = %+v", m.Config)
	}
}

func TestRedactUserinfo(t *testing.T) {
	for in, want := range map[string]string{
		"https://proxy.golang.org,direct":             "https://proxy.golang.org,direct",
		"https://u:p@a.example|https://t@b.example/x": "https://REDACTED@a.example|https://REDACTED@b.example/x",
		"off": "off",
	} {
		if got := redactUserinfo(in); got != want {
			t.Errorf("redactUserinfo(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestAChildProcessNestsItsBundle(t *testing.T) {
	t.Setenv(parentEnv, "")
	parent := filepath.Join(t.TempDir(), "parent")
	env := map[string]string{"VXC_DEBUG": "counters", "VXC_DEBUG_DIR": filepath.Join(t.TempDir(), "ignored"), parentEnv: parent}
	stop := Begin(environ(env), &bytes.Buffer{})
	nested := os.Getenv(parentEnv)
	stop()
	if filepath.Dir(nested) != filepath.Join(parent, "children") {
		t.Fatalf("child bundle at %q, want under %s", nested, parent)
	}
	if _, err := os.Stat(filepath.Join(nested, "report.json")); err != nil {
		t.Errorf("child report missing: %v", err)
	}
	if v := os.Getenv(parentEnv); v != parent {
		t.Errorf("%s = %q after stop, want the parent's %q back", parentEnv, v, parent)
	}
}

func TestEventsAreWrittenInOrder(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "out")
	stop := Begin(environ(map[string]string{"VXC_DEBUG": "counters", "VXC_DEBUG_DIR": dir}), &bytes.Buffer{})
	Event("test.select", "a", "changed a.go")
	Event("test.select", "b", "imports a")
	stop()
	b, err := os.ReadFile(filepath.Join(dir, "events.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	var first, second EventRow
	if len(lines) != 2 || json.Unmarshal([]byte(lines[0]), &first) != nil || json.Unmarshal([]byte(lines[1]), &second) != nil {
		t.Fatalf("events.jsonl = %q", b)
	}
	if first.Subject != "a" || second.Reason != "imports a" || second.AtS < first.AtS {
		t.Errorf("events = %+v, %+v", first, second)
	}
	Event("test.select", "c", "after stop")
	if len(events) != 0 {
		t.Errorf("recorded after stop: %+v", events)
	}
}
