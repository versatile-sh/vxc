package app

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/resultcache"
)

func TestTheDebugSettingIsPartOfTheKeyOfAKeptBinary(t *testing.T) {
	dir := t.TempDir()
	lib := filepath.Join(dir, "x")
	if err := os.MkdirAll(lib, 0o750); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{"x.go": "package x\n", "_testmain.go": "package main\n"} {
		if err := os.WriteFile(filepath.Join(lib, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	x := &load.Package{ImportPath: "example.com/x", Name: "x", Dir: lib, GoFiles: []string{"x.go"}, Module: &load.Module{Path: "example.com/x", Dir: dir}}
	main := &load.Package{ImportPath: "example.com/x.test", Name: "main", Dir: lib, GoFiles: []string{"_testmain.go"}, Imported: []*load.Package{x}}
	key := func(debug bool) string {
		ld := loaded{res: &load.Result{Packages: []*load.Package{x, main}}, env: map[string]string{}, hashes: resultcache.NewFileHashes(time.Now), dir: dir, debug: debug}
		keys, links := mainKeys(t.Context(), goFlags{}, ld, []*load.Package{main}, false)
		return keys["example.com/x"].String() + links["example.com/x"].String()
	}
	if plain, debug := key(false), key(true); plain == debug || plain != key(false) {
		t.Fatalf("a debug build and a default one must not share a key, and one setting must keep its own: %s %s", plain, debug)
	}
}

func TestADebugRunLinksWithoutStrippingAndKeepsTheUserLdflags(t *testing.T) {
	cases := []struct {
		debug bool
		env   string
		want  []string
	}{
		{false, "", []string{"-ldflags=-s -w"}},
		{false, "-ldflags=-X=main.v=1", []string{"-ldflags=-X=main.v=1 -s -w"}},
		{true, "", nil},
		{true, "-ldflags=-X=main.v=1", nil},
	}
	for _, c := range cases {
		if got := (options{debug: c.debug}).stripped(c.env); !slices.Equal(got, c.want) {
			t.Errorf("debug %v GOFLAGS %q: got %q, want %q", c.debug, c.env, got, c.want)
		}
	}
}

func TestOneDebugSettingDecidesTheCompileAndTheLink(t *testing.T) {
	for _, debug := range []bool{false, true} {
		in, ok := nativeInstrument("", nil, t.TempDir(), nil, (options{debug: debug}).stripped("") != nil)
		if !ok || in.KeepDebug != debug {
			t.Errorf("debug %v: keep debug %v, ok %v", debug, in.KeepDebug, ok)
		}
	}
}
