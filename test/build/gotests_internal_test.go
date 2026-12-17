package build

import (
	"os"
	"path/filepath"
	"testing"
)

func TestATestMayStartGoThroughAnythingItLinks(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "run.go"), []byte("package run\n\nvar tool = \"go\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	node := func(path string, standard bool, imports, deps []string, files ...string) *Node {
		return &Node{listed: listed{ImportPath: path, Dir: dir, Standard: standard, Imports: imports, Deps: deps, GoFiles: files}}
	}
	g := &Graph{nodes: map[string]*Node{}}
	for _, n := range []*Node{
		node("os/exec", true, nil, nil, "run.go"),
		node("m/run", false, []string{"os/exec"}, []string{"os/exec"}, "run.go"),
		node("m/text", false, nil, nil, "run.go"),
		node("golang.org/x/tools/go/packages", false, nil, nil),
		node("m/a [m/a.test]", false, []string{"m/run"}, []string{"m/run", "os/exec"}),
		node("m/b [m/b.test]", false, []string{"m/text"}, []string{"m/text", "os/exec"}),
		node("m/c_test [m/c.test]", false, nil, []string{"golang.org/x/tools/go/packages"}),
	} {
		g.nodes[n.ImportPath] = n
	}
	for pkg, want := range map[string]bool{"m/a": true, "m/b": false, "m/c": true, "m/gone": false} {
		if got := g.mayStartGo([]string{pkg}); got != want {
			t.Errorf("%s may start go: %v, want %v", pkg, got, want)
		}
	}
}
