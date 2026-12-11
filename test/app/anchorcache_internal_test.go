package app

import (
	"maps"
	"os"
	"path/filepath"
	"testing"

	"github.com/versatile-sh/vxc/kit/load"
)

func anchorFixture(t *testing.T) (pkgs []*load.Package, dir string) {
	t.Helper()
	dir = t.TempDir()
	files := map[string]string{
		"a.go":      "package p\n\nimport \"os/exec\"\n\nfunc Run() { _ = exec.Command(\"x\") }\n",
		"b.go":      "package p\n\nfunc Quiet() int { return 1 }\n",
		"broken.go": "package p\n\nfunc (\n",
	}
	var names []string
	for name, src := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
		names = append(names, name)
	}
	return []*load.Package{{ImportPath: "example.com/p", Dir: dir, GoFiles: names, Imports: []string{"os/exec"}}}, dir
}

func parsesOf(t *testing.T, pkgs []*load.Package, store *anchorStore) (anchors, int64) {
	t.Helper()
	before := anchorParses.Load()
	a := newAnchors(pkgs, store)
	return a, anchorParses.Load() - before
}

func TestAnchorsOfUnchangedFilesAreNotParsedAgain(t *testing.T) {
	pkgs, dir := anchorFixture(t)
	cache := t.TempDir()
	cold, n := parsesOf(t, pkgs, openAnchorStore(cache, "build-1"))
	if n != 3 {
		t.Fatalf("a cold run parsed %d files, want 3", n)
	}
	if !cold["example.com/p.Run"] || !cold["example.com/p.init"] {
		t.Fatalf("cold anchors %v lack the process maker and the conservative mark of the unparsable file", cold)
	}
	warm, n := parsesOf(t, pkgs, openAnchorStore(cache, "build-1"))
	if n != 0 {
		t.Errorf("a second run parsed %d unchanged files, want 0", n)
	}
	if !maps.Equal(cold, warm) {
		t.Errorf("anchors changed with the cache: cold %v, warm %v", cold, warm)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.go"), []byte("package p\n\nfunc Quiet() int { return 2 }\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, n := parsesOf(t, pkgs, openAnchorStore(cache, "build-1")); n != 1 {
		t.Errorf("one changed file made %d parses, want 1", n)
	}
	if _, n := parsesOf(t, pkgs, openAnchorStore(cache, "build-2")); n != 3 {
		t.Errorf("another vxtest build parsed %d files, want all 3", n)
	}
}

func TestAnchorsWorkWithoutAStore(t *testing.T) {
	pkgs, _ := anchorFixture(t)
	a, n := parsesOf(t, pkgs, nil)
	if n != 3 || !a["example.com/p.Run"] {
		t.Fatalf("parses %d anchors %v", n, a)
	}
}
