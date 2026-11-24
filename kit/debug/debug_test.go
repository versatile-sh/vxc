package debug

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

var (
	testCounter = NewCounter("test.counter")
	testSpan    = NewSpan("test.span")
)

func TestBegin(t *testing.T) {
	tests := []struct {
		name  string
		modes string
		files []string
		out   string
	}{
		{"all", "cpu,heap,allocs,trace,counters", []string{"cpu.pprof", "heap.pprof", "allocs.pprof", "trace.out", "report.json"}, "test.counter"},
		{"contention", "mutex,block,counters", []string{"mutex.pprof", "block.pprof", "report.json"}, "test.counter"},
		{"counters only", "counters", []string{"report.json"}, "test.span"},
		{"unknown mode", "bogus,counters", []string{"report.json"}, `unknown mode "bogus"`},
		{"live without tag", "live", []string{"report.json"}, "vxc debug"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "out")
			env := map[string]string{"VXC_DEBUG": tc.modes, "VXC_DEBUG_DIR": dir, "VXC_DEBUG_ADDR": "127.0.0.1:0"}
			var out bytes.Buffer
			stop := Begin(func(k string) string { return env[k] }, &out)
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
	Begin(func(k string) string { return map[string]string{"VXC_DEBUG_DIR": dir}[k] }, &out)()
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

func TestWatchdogReportsAStalledSpanAndStaysQuietWhileProgressMoves(t *testing.T) {
	env := map[string]string{"VXC_DEBUG": "watchdog", "VXC_DEBUG_DIR": filepath.Join(t.TempDir(), "out"), "VXC_DEBUG_STALL": "80ms"}
	var out lockedBuffer
	stop := Begin(func(k string) string { return env[k] }, &out)
	for range 10 {
		testCounter.Add(1)
		time.Sleep(20 * time.Millisecond)
	}
	if strings.Contains(out.String(), "no progress") {
		t.Fatalf("reported a stall while the counter moved:\n%s", out.String())
	}
	end := testSpan.Start()
	deadline := time.Now().Add(5 * time.Second)
	for !strings.Contains(out.String(), "goroutine ") && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	end()
	stop()
	got := out.String()
	for _, want := range []string{"no progress for 80ms", "open spans: test.span x1", "goroutine "} {
		if !strings.Contains(got, want) {
			t.Errorf("watchdog output lacks %q:\n%.600s", want, got)
		}
	}
}

func TestWatchdogRejectsABadStall(t *testing.T) {
	env := map[string]string{"VXC_DEBUG": "watchdog", "VXC_DEBUG_DIR": filepath.Join(t.TempDir(), "out"), "VXC_DEBUG_STALL": "soon"}
	var out lockedBuffer
	Begin(func(k string) string { return env[k] }, &out)()
	if !strings.Contains(out.String(), "VXC_DEBUG_STALL") {
		t.Errorf("a bad VXC_DEBUG_STALL went unreported:\n%s", out.String())
	}
}
