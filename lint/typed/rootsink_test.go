package typed_test

import (
	"path/filepath"
	"slices"
	"sync"
	"testing"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/typed"
	"github.com/versatile-sh/vxc/lint/typed/full"
)

type recordingSink struct {
	mu       sync.Mutex
	planned  []string
	done     map[string]int
	findings []port.Finding
}

func (s *recordingSink) Planned(ids []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.planned = append(s.planned, ids...)
}

func (s *recordingSink) Done(id string, findings []port.Finding, _ bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.done[id]++
	s.findings = append(s.findings, findings...)
}

func TestARootSinkHearsEveryRootOnceWithTheRunsFindings(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/m\n\ngo 1.22\n")
	writeFile(t, filepath.Join(dir, "a/a.go"), "package a\n\nimport \"fmt\"\n\nfunc F() { fmt.Printf(\"%d\", \"x\") }\n")
	writeFile(t, filepath.Join(dir, "a/a_test.go"), "package a\n\nimport (\n\t\"fmt\"\n\t\"testing\"\n)\n\nfunc TestF(t *testing.T) { fmt.Printf(\"%d\", \"y\") }\n")
	writeFile(t, filepath.Join(dir, "a/x_test.go"), "package a_test\n\nimport (\n\t\"fmt\"\n\t\"testing\"\n)\n\nfunc TestX(t *testing.T) { fmt.Printf(\"%s\", 1) }\n")
	writeFile(t, filepath.Join(dir, "b/b.go"), "package b\n\nimport \"fmt\"\n\nfunc G() { fmt.Printf(\"%d\", \"z\") }\n")
	as, err := full.Select([]string{"printf"})
	if err != nil {
		t.Fatal(err)
	}
	sink := &recordingSink{done: map[string]int{}}
	res, err := typed.Run(t.Context(), typed.Options{Dir: dir, Patterns: []string{"./..."}, Analyzers: as, Loader: typed.GoList{}, Workers: 2, Version: "v1", Levers: typed.AllLevers(), Roots: sink})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"example.com/m/a [example.com/m/a.test]", "example.com/m/a_test [example.com/m/a.test]", "example.com/m/b"}
	slices.Sort(sink.planned)
	if !slices.Equal(sink.planned, want) {
		t.Errorf("Planned = %q, want %q", sink.planned, want)
	}
	for _, id := range want {
		if sink.done[id] != 1 {
			t.Errorf("Done(%q) called %d times, want once", id, sink.done[id])
		}
	}
	got := slices.Clone(sink.findings)
	port.SortFindings(got)
	got = slices.Compact(got)
	if len(res.Findings) != 4 || !slices.Equal(got, res.Findings) {
		t.Errorf("sink findings = %v, want the run's four findings %v", got, res.Findings)
	}
}
