package golang_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/golang"
)

func TestLoadIntoEqualsLoadAndReusesTheBuffer(t *testing.T) {
	dir := t.TempDir()
	b := golang.NewBuild(nil, nil)
	buf := make([]byte, 0, 4096)
	for _, n := range []int{0, 1, 14, 511, 512, 513, 4095, 4096, 4097, 70000} {
		src := "package p\n" + strings.Repeat("x", n)
		path := filepath.Join(dir, "f.go")
		if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
		want, wantOK, wantErr := b.Load(path)
		got, gotOK, gotErr := b.LoadInto(path, buf[:0])
		if !bytes.Equal(got, want) || gotOK != wantOK || (gotErr == nil) != (wantErr == nil) || got == nil {
			t.Fatalf("n=%d: LoadInto = %d bytes, %v, %v; Load = %d bytes, %v, %v", n, len(got), gotOK, gotErr, len(want), wantOK, wantErr)
		}
		if len(src) < cap(buf) && &got[0] != &buf[:1][0] {
			t.Fatalf("n=%d: the file fitting the buffer was read into another one", n)
		}
	}
	empty := filepath.Join(dir, "empty.go")
	if err := os.WriteFile(empty, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if got, _, err := b.LoadInto(empty, nil); err != nil || got == nil || len(got) != 0 {
		t.Fatalf("empty file: %v, %v", got, err)
	}
	if _, _, err := b.LoadInto(filepath.Join(dir, "missing.go"), buf); err == nil {
		t.Fatal("a missing file is not an error")
	}
}

func BenchmarkLoadInto(b *testing.B) {
	dir := b.TempDir()
	bld := golang.NewBuild(nil, nil)
	var paths []string
	for i, n := range []int{300, 2000, 6000, 11000, 30000} {
		path := filepath.Join(dir, "f"+strings.Repeat("x", i)+".go")
		if err := os.WriteFile(path, []byte("package p\n"+strings.Repeat("x", n)), 0o600); err != nil {
			b.Fatal(err)
		}
		paths = append(paths, path)
	}
	buf := make([]byte, 0, 64<<10)
	b.ReportAllocs()
	for b.Loop() {
		for _, p := range paths {
			if _, _, err := bld.LoadInto(p, buf); err != nil {
				b.Fatal(err)
			}
		}
	}
}

func TestLoadIntoErrorsReadLikeOsReadFile(t *testing.T) {
	dir := t.TempDir()
	b := golang.NewBuild(nil, nil)
	folder := filepath.Join(dir, "d.go")
	if err := os.Mkdir(folder, 0o750); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{folder, filepath.Join(dir, "missing.go")} {
		_, want := os.ReadFile(path)
		_, _, got := b.LoadInto(path, nil)
		if got == nil || want == nil || got.Error() != want.Error() {
			t.Fatalf("%s: LoadInto error %v, os.ReadFile error %v", path, got, want)
		}
	}
}
