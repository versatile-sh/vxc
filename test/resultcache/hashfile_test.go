package resultcache

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/kit/load"
)

func TestHashFileStreamsWithinABudgetAndMatchesTheWholeFileDigest(t *testing.T) {
	path := filepath.Join(t.TempDir(), "big.go")
	body := make([]byte, 16<<20)
	for i := range body {
		body[i] = byte(i)
	}
	if err := os.WriteFile(path, body, 0o600); err != nil {
		t.Fatal(err)
	}
	want := sha256.New()
	fmt.Fprintf(want, "file big.go %d\n", len(body))
	want.Write(body)
	got := sha256.New()
	buf := make([]byte, hashBuffer)
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	if err := hashFile(got, path, "big.go", buf); err != nil {
		t.Fatal(err)
	}
	runtime.ReadMemStats(&after)
	if string(got.Sum(nil)) != string(want.Sum(nil)) {
		t.Fatal("streamed digest differs from the digest of the header and the whole file")
	}
	if grown := after.TotalAlloc - before.TotalAlloc; grown > 1<<20 {
		t.Fatalf("hashing a %d byte file allocated %d bytes, want under 1 MiB", len(body), grown)
	}
}

func TestOneRunHashesEachPackageDirOnce(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "a.go")
	if err := os.WriteFile(file, []byte("package a\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	p := &load.Package{ImportPath: "ex.com/a", Name: "a", Dir: dir, GoFiles: []string{"a.go"}}
	files := NewFileHashes(time.Now)
	first, err := (&Sources{files: files}).pkgHash(p, make([]byte, hashBuffer))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("package a\n\nconst X = 1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	second, err := (&Sources{files: files}).pkgHash(p, make([]byte, hashBuffer))
	if err != nil {
		t.Fatal(err)
	}
	if string(first) != string(second) {
		t.Fatal("a second Sources of the same run re-read the package files")
	}
	fresh, err := (&Sources{files: NewFileHashes(time.Now)}).pkgHash(p, make([]byte, hashBuffer))
	if err != nil {
		t.Fatal(err)
	}
	if string(fresh) == string(first) {
		t.Fatal("a new run must see the changed file")
	}
}
