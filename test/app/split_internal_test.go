package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/cost"
)

func TestAutoSplitLimitNeedsLongWaitingRuns(t *testing.T) {
	for name, tc := range map[string]struct {
		e     cost.Entry
		total float64
		want  int
	}{
		"waiting and long":     {cost.Entry{Seconds: 10, CPUSeconds: 1}, 10, autoSplitMax},
		"half CPU is the edge": {cost.Entry{Seconds: 10, CPUSeconds: 5}, 10, autoSplitMax},
		"compute bound":        {cost.Entry{Seconds: 10, CPUSeconds: 9}, 10, 0},
		"too short":            {cost.Entry{Seconds: 1.5, CPUSeconds: 0.1}, 1.5, 0},
		"no CPU recorded":      {cost.Entry{Seconds: 10}, 10, 0},
		"no run recorded":      {cost.Entry{}, 10, 0},
		"split run, tests sum": {cost.Entry{Seconds: 3, CPUSeconds: 0.2}, 9, autoSplitMax},
	} {
		if got := autoSplitLimit(tc.e, tc.total); got != tc.want {
			t.Errorf("%s: limit %d, want %d", name, got, tc.want)
		}
	}
}

func TestSplitRefusesATestMainEvenWhenAuto(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "m_test.go"), []byte("package m\n\nimport \"testing\"\n\nfunc TestMain(m *testing.M) { m.Run() }\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	book := cost.Open("", "/repo")
	book.Record("example.com/m", cost.Entry{Seconds: 10, CPUSeconds: 1})
	book.RecordTest("example.com/m", "TestA", 5, true)
	book.RecordTest("example.com/m", "TestB", 5, true)
	p := &load.Package{ImportPath: "example.com/m", Dir: dir, TestGoFiles: []string{"m_test.go"}}
	if parts := splitParts(t.Context(), book, p, "/nonexistent", goFlags{split: -1}); parts != nil {
		t.Fatalf("parts %v, want the package whole", parts)
	}
}
