package linktool

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestSourceWantsALinkerUntilItIsThere(t *testing.T) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		if got := (&Source{Dir: t.TempDir()}).Linker(Toolchain{GOROOT: "/x", Tools: "/x"}); got != "" {
			t.Fatalf("got %q", got)
		}
		return
	}
	dir, tc := t.TempDir(), toolchain(t, t.TempDir())
	s := &Source{Dir: dir}
	for range 2 {
		if got := s.Linker(tc); got != "" {
			t.Fatalf("got %q before the build", got)
		}
	}
	w := s.Wanted()
	if len(w) != 1 || w[0].Toolchain != tc {
		t.Fatalf("wanted %v", w)
	}
	if err := os.MkdirAll(filepath.Dir(w[0].Path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(w[0].Path, nil, 0o700); err != nil {
		t.Fatal(err)
	}
	s = &Source{Dir: dir}
	if got := s.Linker(tc); got != w[0].Path || len(s.Wanted()) != 0 {
		t.Fatalf("got %q, wanted %v", got, s.Wanted())
	}
}

func TestSourceWithoutAPlaceAsksForNothing(t *testing.T) {
	s := &Source{}
	if got := s.Linker(Toolchain{GOROOT: "/x", Tools: "/x"}); got != "" || len(s.Wanted()) != 0 {
		t.Fatalf("got %q, wanted %v", got, s.Wanted())
	}
	var none *Source
	if none.Linker(Toolchain{}) != "" || none.Wanted() != nil {
		t.Fatal("a nil source handed out a linker")
	}
}

func TestTheUserHearsOnceWhyThereIsNoLinker(t *testing.T) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		return
	}
	dir, tc := t.TempDir(), toolchain(t, t.TempDir())
	tc.Version = "go9.99"
	path, err := Path(dir, tc)
	if err != nil {
		t.Fatal(err)
	}
	if err := Build(t.Context(), path, tc, nil); err == nil {
		t.Fatal("built from nothing")
	}
	for i, want := range []int{1, 0} {
		s := &Source{Dir: dir}
		if got := s.Linker(tc); got != "" || len(s.Wanted()) != 0 {
			t.Fatalf("run %d: got %q, wanted %v", i, got, s.Wanted())
		}
		n := s.Notes()
		if len(n) != want {
			t.Fatalf("run %d: notes %q", i, n)
		}
		if want == 1 && (!strings.Contains(n[0], "go9.99: this version of the Go linker is not known") || strings.Contains(n[0], "\n")) {
			t.Fatalf("note %q", n[0])
		}
	}
	Forget(path)
	if _, wanted := Ready(path); !wanted {
		t.Fatal("not tried again")
	}
}
