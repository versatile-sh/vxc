package bundle

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/debug"
)

func write(t *testing.T, r debug.Report, m *debug.Manifest) string {
	t.Helper()
	dir := t.TempDir()
	put := func(name string, v any) {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	put("report.json", r)
	if m != nil {
		put("manifest.json", m)
	}
	return dir
}

func TestDiff(t *testing.T) {
	before := write(t, debug.Report{
		WallS: 2, CPUSelfS: 4, RSSSelfB: 100 << 20, AllocBytes: 50 << 20, GCCycles: 10,
		Counters: []debug.CounterRow{{Name: "lint.files", Sum: 7}},
		Spans:    []debug.SpanRow{{Name: "lint.parse", Count: 7, TotalS: 1}},
	}, &debug.Manifest{Argv: []string{"/a/vxc", "lint", "."}, TreeXXH3: "t1", Env: map[string]string{"GOGC": "100", "VXC_DEBUG": "cpu"}})
	after := write(t, debug.Report{
		WallS: 1, CPUSelfS: 4, RSSSelfB: 80 << 20, AllocBytes: 50 << 20, GCCycles: 5,
		Counters: []debug.CounterRow{{Name: "lint.cache", Sum: 3}, {Name: "lint.files", Sum: 7}},
	}, &debug.Manifest{Argv: []string{"/b/vxc", "lint", "."}, TreeXXH3: "t2", Env: map[string]string{"GOGC": "200", "VXC_DEBUG": "counters"}})
	child := filepath.Join(after, "children", "vxc-typed-42")
	if err := os.MkdirAll(child, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(child, "report.json"), []byte(`{"alloc_bytes": 3145728, "gc_cycles": 2}`), 0o600); err != nil {
		t.Fatal(err)
	}
	a, err := Load(before)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Load(after)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := Diff(&out, a, b); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, want := range []string{"-50.0%", "-20.0%", "new", "lint.parse total s", "differs: input tree: t1 -> t2", "differs: env GOGC: 100 -> 200", "vxc-typed alloc MiB", "vxc-typed gc cycles"} {
		if !strings.Contains(got, want) {
			t.Errorf("diff lacks %q:\n%s", want, got)
		}
	}
	for _, unwanted := range []string{"argv", "VXC_DEBUG"} {
		if strings.Contains(got, unwanted) {
			t.Errorf("diff reports %q, which does not make two runs different:\n%s", unwanted, got)
		}
	}
}

func TestLoad(t *testing.T) {
	if _, err := Load(t.TempDir()); err == nil {
		t.Error("a directory without report.json loaded")
	}
	b, err := Load(write(t, debug.Report{WallS: 1}, nil))
	if err != nil || b.Manifest != nil || b.Report.WallS != 1 {
		t.Errorf("Load without manifest = %+v, %v", b, err)
	}
}
