package trace_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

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
