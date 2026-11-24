package golang_test

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/golang"
)

func TestLoadIntoMatchesTheOSPackage(t *testing.T) {
	dir := t.TempDir()
	b := golang.NewBuild(nil, nil)
	for _, n := range []int{0, 1, 511, 4096, 1 << 20} {
		path := filepath.Join(dir, "f.go")
		if err := os.WriteFile(path, []byte("package p\n"+strings.Repeat("y", n)), 0o600); err != nil {
			t.Fatal(err)
		}
		want, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		got, ok, err := b.LoadInto(path, nil)
		if err != nil || !ok || !bytes.Equal(got, want) {
			t.Fatalf("n=%d: LoadInto = %d bytes, %v, %v; want %d bytes", n, len(got), ok, err, len(want))
		}
	}
	sub := filepath.Join(dir, "d.go")
	if err := os.Mkdir(sub, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{filepath.Join(dir, "missing.go"), sub} {
		_, _, got := b.LoadInto(path, nil)
		_, want := os.ReadFile(path)
		if got == nil || want == nil || got.Error() != want.Error() {
			t.Fatalf("%s: error %v, want %v", path, got, want)
		}
		if errors.Is(got, fs.ErrNotExist) != errors.Is(want, fs.ErrNotExist) {
			t.Fatalf("%s: errors.Is(ErrNotExist) differs: %v vs %v", path, got, want)
		}
	}
}

func BenchmarkLoadIntoSyscalls(b *testing.B) {
	dir := b.TempDir()
	var paths []string
	for i := range 64 {
		path := filepath.Join(dir, "f"+strings.Repeat("x", i%7)+string(rune('a'+i%26))+string(rune('a'+i/26))+".go")
		if err := os.WriteFile(path, []byte("package p\n"+strings.Repeat("// line of text\n", 400)), 0o600); err != nil {
			b.Fatal(err)
		}
		paths = append(paths, path)
	}
	build := golang.NewBuild(nil, nil)
	buf := make([]byte, 0, 1<<16)
	b.ReportAllocs()
	for b.Loop() {
		for _, p := range paths {
			src, _, err := build.LoadInto(p, buf)
			if err != nil {
				b.Fatal(err)
			}
			buf = src[:0]
		}
	}
}
