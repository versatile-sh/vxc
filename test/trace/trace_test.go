package trace_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/test/trace"
)

func TestActionGraphPhasesAndLine(t *testing.T) {
	graph := `[
 {"Mode":"build","Package":"example.com/p [example.com/p.test]","TimeStart":"2026-11-22T10:00:00Z","TimeDone":"2026-11-22T10:00:02Z","Cmd":["compile"],"CmdUser":1500000000,"CmdSys":500000000},
 {"Mode":"build","Package":"fmt","TimeStart":"2026-11-22T10:00:00Z","TimeDone":"2026-11-22T10:00:00Z"},
 {"Mode":"link","Package":"example.com/p.test","TimeStart":"2026-11-22T10:00:02Z","TimeDone":"2026-11-22T10:00:05Z","Cmd":["link"],"CmdUser":3000000000,"CmdSys":0},
 {"Mode":"vet","Package":"example.com/p","TimeStart":"2026-11-22T10:00:02Z","TimeDone":"2026-11-22T10:00:03Z","Cmd":["vet"],"CmdUser":250000000,"CmdSys":250000000},
 {"Mode":"test run","Package":"example.com/p","TimeStart":"2026-11-22T10:00:05Z","TimeDone":"2026-11-22T10:00:06Z"}
]`
	path := filepath.Join(t.TempDir(), "g.json")
	if err := os.WriteFile(path, []byte(graph), 0o600); err != nil {
		t.Fatal(err)
	}
	tr := trace.New()
	cmdCPU, err := tr.AddActionGraph(path)
	if err != nil || cmdCPU != 5.5 {
		t.Fatalf("command cpu %v %v", cmdCPU, err)
	}
	tr.Add(trace.Test, "example.com/p", 1, 0.8, false)
	tr.Tests("example.com/p", 3, 1)
	p := tr.Packages["example.com/p"]
	if p.Phases[trace.Compile].CPU != 2 || p.Phases[trace.Link].CPU != 3 || p.Phases[trace.Vet].CPU != 0.5 || tr.Phases[trace.Compile].Cached != 1 {
		t.Fatalf("phases %+v %+v", p.Phases, tr.Phases)
	}
	line := tr.Line()
	for _, want := range []string{"compile 2.0s cpu (1 run, 1 cached)", "link 3.0s cpu (1 run, 0 cached)", "test 0.8s cpu", "tests 3 run, 1 skipped"} {
		if !strings.Contains(line, want) {
			t.Errorf("line %q lacks %q", line, want)
		}
	}
}

func TestChromeLanesAndHTML(t *testing.T) {
	tr := trace.New()
	at := func(s float64) time.Time {
		return time.Date(2026, 11, 22, 10, 0, 0, 0, time.UTC).Add(time.Duration(s * float64(time.Second)))
	}
	tr.Span(trace.Compile, "a", at(0), at(2))
	tr.Span(trace.Compile, "b", at(1), at(3))
	tr.Span(trace.Link, "a", at(2), at(4))
	tr.Add(trace.Link, "a", 2, 2, false)
	raw, err := tr.Chrome()
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		TraceEvents []struct {
			Name string
			TS   int64
			TID  int
		}
	}
	if err := json.Unmarshal(raw, &doc); err != nil || len(doc.TraceEvents) != 3 {
		t.Fatalf("%v %s", err, raw)
	}
	lanes := map[string]int{}
	for _, e := range doc.TraceEvents {
		lanes[e.Name] = e.TID
	}
	if lanes["compile a"] == lanes["compile b"] || lanes["link a"] != lanes["compile a"] {
		t.Fatalf("overlapping actions on separate lanes, a free lane reused: %v", lanes)
	}
	page := string(tr.HTML("phases", 5))
	if !strings.HasPrefix(page, "<!doctype html>") || !strings.Contains(page, "<td>a</td>") || strings.Contains(page, "http") {
		t.Fatalf("page %q", page)
	}
}
