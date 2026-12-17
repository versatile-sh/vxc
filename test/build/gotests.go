package build

import (
	"bytes"
	"path/filepath"
	"slices"
)

var startGo = []string{
	"github.com/rogpeppe/go-internal/gotooltest",
	"golang.org/x/tools/go/packages",
	"golang.org/x/tools/internal/gocommand",
}

func (g *Graph) mayStartGo(tested []string) bool {
	seen := map[string]bool{}
	starts := func(id string) bool {
		n, ok := g.nodes[id]
		if !ok || seen[id] || n.Standard {
			return false
		}
		seen[id] = true
		if slices.Contains(startGo, plain(id)) || slices.Contains(n.Imports, "go/importer") {
			return true
		}
		return slices.Contains(n.Imports, "os/exec") && slices.ContainsFunc(n.GoFiles, func(name string) bool {
			src, err := readFile(filepath.Join(n.Dir, name))
			return err == nil && (bytes.Contains(src, []byte(`"go"`)) || bytes.Contains(src, []byte("`go`")))
		})
	}
	for _, t := range tested {
		suffix := " [" + t + ".test]"
		for _, id := range []string{t, t + suffix, t + "_test" + suffix} {
			if n, ok := g.nodes[id]; ok && (starts(id) || slices.ContainsFunc(n.Deps, starts)) {
				return true
			}
		}
	}
	return false
}
