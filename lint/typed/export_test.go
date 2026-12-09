package typed_test

import (
	"bytes"
	"path/filepath"
	"sync"
	"testing"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/lint/typed"
	"github.com/versatile-sh/vxc/lint/typed/full"
)

type recordingStore struct {
	*cache.Memory
	mu   sync.Mutex
	puts [][]byte
}

func (s *recordingStore) Put(k cache.Key, v []byte) error {
	s.mu.Lock()
	s.puts = append(s.puts, bytes.Clone(v))
	s.mu.Unlock()
	return s.Memory.Put(k, v)
}

func TestAPackageStoresItsOwnDeclarationsAndNotThoseItImports(t *testing.T) {
	const marker = "OnlyDeclaredInPackageA"
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/shallow\n\ngo 1.22\n")
	writeFile(t, filepath.Join(dir, "a/a.go"), "package a\n\ntype Wide struct {\n\t"+marker+" int\n}\n")
	writeFile(t, filepath.Join(dir, "b/b.go"), "package b\n\nimport \"example.com/shallow/a\"\n\nfunc Make() a.Wide { return a.Wide{} }\n")
	writeFile(t, filepath.Join(dir, "c/c.go"), "package c\n\nimport \"example.com/shallow/b\"\n\nvar V = b.Make()."+marker+"\n")
	as, err := full.Select([]string{"govet"})
	if err != nil {
		t.Fatal(err)
	}
	for _, shared := range []bool{true, false} {
		store := &recordingStore{Memory: cache.NewMemory()}
		levers := typed.AllLevers()
		levers.SharedImports = shared
		res, err := typed.Run(t.Context(), typed.Options{Dir: dir, Patterns: []string{"./..."}, Analyzers: as, Loader: typed.GoList{}, Store: store, Workers: 2, Version: "v1", Levers: levers})
		if err != nil || len(res.Errors) > 0 {
			t.Fatalf("shared imports %v: %v %v", shared, err, res.Errors)
		}
		carrying := 0
		for _, v := range store.puts {
			if bytes.Contains(v, []byte(marker)) {
				carrying++
			}
		}
		if carrying != 1 {
			t.Errorf("shared imports %v: %d stored entries carry a field declared in package a; want only the entry of package a, with b and c naming it", shared, carrying)
		}
	}
}
