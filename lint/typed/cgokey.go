package typed

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

var gcOnlyDirectives = [][]byte{[]byte("//go:linkname"), []byte("//go:wasmimport"), []byte("//go:wasmexport"), []byte("//go:cgo_")}

var testMainDeps = []string{"os", "reflect", "runtime", "testing", "testing/internal/testdeps"}

func (g *graph) exportCgoImports(ctx context.Context, cgo []*node) error {
	ex, ok := unwrapList(g.opts.Loader).(importExporter)
	if !ok {
		return nil
	}
	built := g.compileCheckFootprint()
	if len(built) == 0 {
		return nil
	}
	seen := map[*node]bool{}
	var imports []string
	var walk func(*node)
	walk = func(n *node) {
		for _, d := range n.deps {
			if seen[d] {
				continue
			}
			seen[d] = true
			if path := d.pkg.Path(); built[path] && !slices.Contains(imports, path) {
				imports = append(imports, path)
			}
			walk(d)
		}
	}
	batch := map[string]bool{}
	for _, n := range cgo {
		batch[n.pkg.Path()] = true
	}
	for _, n := range g.nodes {
		if batch[n.pkg.Path()] {
			walk(n)
		}
	}
	if len(imports) == 0 {
		return nil
	}
	slices.Sort(imports)
	if g.opts.Timed {
		bg, stop := context.WithCancel(ctx)
		g.stopExport = stop
		go func() { _ = ex.ExportImports(bg, g.opts.Dir, imports) }()
		return nil
	}
	if err := ex.ExportImports(ctx, g.opts.Dir, imports); err != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	return nil
}

func (g *graph) stopBackgroundExport() {
	if g.stopExport != nil {
		g.stopExport()
	}
}

func (g *graph) compileCheckFootprint() map[string]bool {
	risky := map[string]bool{}
	for _, n := range g.nodes {
		p := n.pkg
		if p.Standard || p.ForTest != "" || strings.Contains(p.ID, " ") || !editableModule(p.Module) {
			continue
		}
		files := slices.Concat(p.GoFiles, p.CgoFiles)
		if !g.opts.NoTests {
			files = slices.Concat(files, p.TestGoFiles, p.XTestGoFiles)
		}
		if len(p.SFiles)+len(p.SysoFiles) > 0 || slices.ContainsFunc(files, func(f string) bool { return hasDirective(p.Dir, f) }) {
			risky[p.ID] = true
		}
	}
	if len(risky) == 0 {
		return nil
	}
	built := map[string]bool{}
	var mark func(*node)
	mark = func(n *node) {
		if built[n.pkg.ID] {
			return
		}
		built[n.pkg.ID] = true
		for _, d := range n.deps {
			mark(d)
		}
	}
	for _, n := range g.nodes {
		p := n.pkg
		path := p.Path()
		if risky[path] && p.ForTest == "" || !g.opts.NoTests && risky[p.ForTest] {
			mark(n)
		}
	}
	if !g.opts.NoTests {
		for _, id := range testMainDeps {
			if n := g.byID[id]; n != nil {
				mark(n)
			}
		}
	}
	out := make(map[string]bool, len(built))
	for id := range built {
		path, _, _ := strings.Cut(id, " ")
		out[path] = true
	}
	return out
}

func editableModule(m *Module) bool {
	return m == nil || m.Main || m.Replace != nil && m.Replace.Version == ""
}

func hasDirective(dir, file string) bool {
	if !filepath.IsAbs(file) {
		file = filepath.Join(dir, file)
	}
	src, err := os.ReadFile(filepath.Clean(file))
	return err == nil && slices.ContainsFunc(gcOnlyDirectives, func(d []byte) bool { return bytes.Contains(src, d) })
}
