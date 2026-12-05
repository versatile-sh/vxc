package cache

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func indexPaths(t *testing.T, r *Run) []string {
	t.Helper()
	b, err := os.ReadFile(r.file)
	if err != nil {
		t.Fatal(err)
	}
	m := decodeIndex(b)
	if m == nil {
		t.Fatal("the index does not decode")
	}
	paths := make([]string, 0, len(m))
	for p := range m {
		paths = append(paths, filepath.Base(p))
	}
	slices.Sort(paths)
	return paths
}

func TestRetainKeepsUntouchedRecordsOfRegularFilesThatStillExist(t *testing.T) {
	for _, retain := range []bool{false, true} {
		dir := t.TempDir()
		s, err := Open(filepath.Join(dir, "c"), time.Now)
		if err != nil {
			t.Fatal(err)
		}
		names := []string{"a.go", "b.go", "gone.go", "target.go"}
		for _, n := range names {
			if err := os.WriteFile(filepath.Join(dir, n), []byte(n), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.Symlink(filepath.Join(dir, "target.go"), filepath.Join(dir, "link.go")); err != nil {
			t.Fatal(err)
		}
		put := func(r *Run, n string) {
			p := r.Probe(filepath.Join(dir, n))
			src, err := r.ReadFile(&p)
			if err != nil {
				t.Fatal(err)
			}
			r.Read(&p, src)
			r.Get(&p)
			r.Put(&p, []byte("v"))
		}
		r := s.Begin(dir, Hash{})
		for _, n := range append(names, "link.go") {
			put(r, n)
		}
		if err := r.Close(); err != nil {
			t.Fatal(err)
		}
		if got, want := indexPaths(t, r), []string{"a.go", "b.go", "gone.go", "link.go", "target.go"}; !slices.Equal(got, want) {
			t.Fatalf("first run indexed %v, want %v", got, want)
		}
		for _, n := range []string{"gone.go", "target.go"} {
			if err := os.Remove(filepath.Join(dir, n)); err != nil {
				t.Fatal(err)
			}
		}
		r = s.Begin(dir, Hash{})
		r.Retain = retain
		put(r, "a.go")
		if err := r.Close(); err != nil {
			t.Fatal(err)
		}
		want := []string{"a.go"}
		if retain {
			want = []string{"a.go", "b.go"}
		}
		if got := indexPaths(t, r); !slices.Equal(got, want) {
			t.Errorf("retain=%v: narrow run indexed %v, want %v", retain, got, want)
		}
	}
}
