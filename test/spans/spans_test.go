package spans_test

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/test/spans"
)

func TestTracingOffAllocatesNothingOnTheHotPath(t *testing.T) {
	ctx := t.Context()
	cmd := &exec.Cmd{}
	allocs := testing.AllocsPerRun(200, func() {
		inner, sp := spans.Start(ctx, "test", "example.com/p")
		sp.Str("result", "hit")
		sp.Int("bytes", 42)
		m := spans.Begin(inner)
		m.Done(cmd, nil)
		m.DoneAs("p.test", nil, nil, nil)
		sp.End()
	})
	if allocs != 0 {
		t.Fatalf("tracing off allocated %v times per span; it must allocate nothing", allocs)
	}
	if spans.On(ctx) {
		t.Fatal("a context without a trace reports tracing on")
	}
}

func records(t *testing.T, raw []byte) []map[string]any {
	t.Helper()
	var out []map[string]any
	sc := bufio.NewScanner(bytes.NewReader(raw))
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		var m map[string]any
		if err := json.Unmarshal(sc.Bytes(), &m); err != nil {
			t.Fatalf("line %q: %v", sc.Text(), err)
		}
		if m["v"] != float64(spans.Schema) {
			t.Fatalf("line without v=%d: %q", spans.Schema, sc.Text())
		}
		out = append(out, m)
	}
	return out
}

func TestTracingOnRecordsSpansSpawnsAndTheRun(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "trace.jsonl")
	rec, err := spans.Open(path, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	ctx := rec.Context(t.Context())
	outer, sp := spans.Start(ctx, "git", "since")
	sp.Str("result", "ok")
	cmd := exec.CommandContext(outer, os.Args[0], "-test.run=^$", "https://user:secret@example.com/cache")
	if err := spans.Run(outer, cmd); err != nil {
		t.Fatal(err)
	}
	sp.End()
	var summary bytes.Buffer
	if err := rec.Close("vxtest", &summary); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(raw, []byte("secret")) {
		t.Fatalf("the trace holds a URL password: %s", raw)
	}
	got := records(t, raw)
	if len(got) != 3 || got[0]["kind"] != "spawn" || got[1]["kind"] != "span" || got[2]["kind"] != "run" {
		t.Fatalf("records: %v", got)
	}
	spawn, span := got[0], got[1]
	if spawn["parent"] != span["id"] || span["parent"] != float64(0) || spawn["exit"] != float64(0) {
		t.Fatalf("spawn %v under span %v", spawn, span)
	}
	for _, k := range []string{"start_us", "end_us", "wall_us", "user_us", "sys_us", "cpu_us", "rss_kib"} {
		if _, ok := spawn[k]; !ok {
			t.Fatalf("spawn without %s: %v", k, spawn)
		}
	}
	if span["phase"] != "git" || span["name"] != "since" || span["attrs"].(map[string]any)["result"] != "ok" || span["end_us"].(float64) < span["start_us"].(float64) {
		t.Fatalf("span: %v", span)
	}
	if lines := strings.Split(strings.TrimSpace(summary.String()), "\n"); len(lines) != 3 || !strings.Contains(lines[2], "*.test x1") {
		t.Fatalf("summary: %q", summary.String())
	}
}

type host struct {
	mu    sync.Mutex
	id    uint64
	start time.Time
	lines [][]byte
}

func (h *host) NextID() uint64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.id++
	return h.id
}

func (h *host) Elapsed() time.Duration { return time.Since(h.start) }

func (h *host) WriteLine(line []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.lines = append(h.lines, bytes.Clone(line))
}

func TestAHostSplicesVxtestRecordsIntoItsOwnTrace(t *testing.T) {
	h := &host{id: 40, start: time.Now().Add(-time.Hour)}
	ctx := spans.Within(t.Context(), h, 7)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			inner, sp := spans.Start(ctx, "test", "p")
			_, child := spans.Start(inner, "decode", "p")
			child.End()
			sp.End()
		})
	}
	wg.Wait()
	got := records(t, bytes.Join(h.lines, nil))
	if len(got) != 16 {
		t.Fatalf("%d records, want 16", len(got))
	}
	ids, parents := map[float64]bool{}, map[float64]float64{}
	for _, r := range got {
		id := r["id"].(float64)
		if ids[id] || id <= 40 {
			t.Fatalf("id %v repeated or not from the host: %v", id, r)
		}
		ids[id] = true
		parents[id] = r["parent"].(float64)
		if r["start_us"].(float64) < float64(time.Hour.Microseconds()) {
			t.Fatalf("times not on the host's origin: %v", r)
		}
	}
	for _, r := range got {
		p := parents[r["id"].(float64)]
		switch r["phase"] {
		case "test":
			if p != 7 {
				t.Fatalf("a top span's parent is %v, want the host's span 7", p)
			}
		case "decode":
			if !ids[p] {
				t.Fatalf("a child span's parent %v is not a vxtest span", p)
			}
		}
	}
}
