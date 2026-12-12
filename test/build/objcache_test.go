package build_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/test/build"
)

func TestGoBuiltTestArchivesAreLinkedAndOnlyTheTestMainIsCompiledOnceAndThenCached(t *testing.T) {
	environ := env(t)
	dir := setup(t, fixtures[0])
	pkg := build.Package{ImportPath: "example.com/m/p", Dir: filepath.Join(dir, "p"), ModulePath: "example.com/m", GoVersion: "1.27",
		GoFiles: fixtures[0].goFiles, TestGoFiles: fixtures[0].testGoFiles, XTestGoFiles: fixtures[0].xtestGoFiles}
	cache := t.TempDir()
	objs := build.NewObjects(cache, time.Now)
	work := filepath.Join(t.TempDir(), "w")
	binary := func() []byte {
		t.Helper()
		if err := os.RemoveAll(work); err != nil {
			t.Fatal(err)
		}
		bin := filepath.Join(t.TempDir(), "p.test")
		if err := build.Build(t.Context(), build.Request{Package: pkg, Binary: bin, Work: work, Env: environ, Objects: objs}); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(bin)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	archives := func() int {
		t.Helper()
		matches, err := filepath.Glob(filepath.Join(cache, "*", "*.a"))
		if err != nil {
			t.Fatal(err)
		}
		return len(matches)
	}
	first := binary()
	if n := archives(); n != 1 {
		t.Fatalf("%d archives compiled and stored, want 1: go list -test -export built the test archives, only the test main is compiled", n)
	}
	if again := binary(); !bytes.Equal(first, again) || archives() != 1 {
		t.Fatalf("an identical second run: same binary %v, archives %d, want true and 1: the test main must come from the cache", bytes.Equal(first, again), archives())
	}
	test := filepath.Join(pkg.Dir, "p_test.go")
	src, err := os.ReadFile(test)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(test, append(src, []byte("\nfunc TestAdded(t *testing.T) {}\n")...), 0o600); err != nil {
		t.Fatal(err)
	}
	if edited := binary(); bytes.Equal(first, edited) || archives() != 2 {
		t.Fatalf("after an edit of the test file: binary changed %v, archives %d, want true and 2: only the test main is compiled again", !bytes.Equal(first, edited), archives())
	}
}
