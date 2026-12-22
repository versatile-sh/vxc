package typed

import (
	"slices"

	"github.com/versatile-sh/vxc/kit/cache"
)

type citedFile struct {
	Name string
	Sum  cache.Key
}

func (n *node) cite(file string) {
	n.citesMu.Lock()
	defer n.citesMu.Unlock()
	if !slices.Contains(n.cites, file) {
		n.cites = append(n.cites, file)
	}
}

func (g *graph) citedFiles(names []string) ([]citedFile, bool) {
	var out []citedFile
	for _, name := range names {
		sum, ok := g.sourceSum(name)
		if !ok {
			return nil, false
		}
		out = append(out, citedFile{name, sum})
	}
	return out, true
}

func (g *graph) stillCited(files []citedFile) bool {
	return !slices.ContainsFunc(files, func(f citedFile) bool {
		sum, ok := g.sourceSum(f.Name)
		return !ok || sum != f.Sum
	})
}

func (g *graph) sourceSum(name string) (cache.Key, bool) {
	g.sourcesOnce.Do(func() {
		g.sources = map[string]bool{}
		for _, n := range g.nodes {
			for _, f := range n.files() {
				g.sources[f] = true
			}
		}
	})
	if !g.sources[name] || g.opts.overlay != nil {
		return cache.Key{}, false
	}
	sum, err := g.extraFileSum(name)
	return sum, err == nil
}
