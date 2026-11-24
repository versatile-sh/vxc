package module

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/port"
)

func TestWithinEqualsCutPrefix(t *testing.T) {
	mods := []string{"a", "a/b", "github.com/x/y", ""}
	imps := []string{"a", "a/b", "a/b/c", "ab", "a/", "a/b/", "github.com/x/y", "github.com/x/y/z", "github.com/x/yz", "", "/", "b"}
	for _, m := range mods {
		for _, i := range imps {
			want, wantOK := "", false
			if i == m {
				want, wantOK = "", true
			} else {
				want, wantOK = strings.CutPrefix(i, m+"/")
			}
			if got, ok := Within(m, i); got != want || ok != wantOK {
				t.Fatalf("Within(%q, %q) = %q, %v; want %q, %v", m, i, got, ok, want, wantOK)
			}
		}
	}
}

func TestHasDirEqualsSplit(t *testing.T) {
	reference := func(f port.File, names ...string) bool {
		dir, ok := Rel(f)
		if !ok {
			dir = filepath.ToSlash(filepath.Dir(f.Path))
		}
		for _, e := range strings.Split(dir, "/") {
			if slices.Contains(names, e) {
				return true
			}
		}
		return false
	}
	files := []port.File{
		{Rel: "app/x", Module: "m", PkgPath: "m/app/x", Path: "/w/app/x/f.go"},
		{Rel: "", Module: "m", PkgPath: "m", Path: "/w/f.go"},
		{Rel: "a/b", Module: "m", PkgPath: "m/a/b", Path: "/w/a/b/f.go"},
		{Path: "/w/cmd/f.go"},
		{Path: "f.go"},
	}
	for _, f := range files {
		for _, names := range [][]string{nil, {"app"}, {"cmd", "x"}, {""}, {"w"}, {"a", "b"}} {
			if got, want := HasDir(f, names...), reference(f, names...); got != want {
				t.Fatalf("HasDir(%+v, %v) = %v, reference %v", f, names, got, want)
			}
		}
	}
}
