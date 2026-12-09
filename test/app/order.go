package app

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/versatile-sh/vxc/kit/load"
)

func inPatternOrder(pkgs []*load.Package, patterns []string, dir string) []*load.Package {
	if len(patterns) < 2 {
		return pkgs
	}
	matchers := make([]func(*load.Package) bool, len(patterns))
	for i, p := range patterns {
		matchers[i] = patternMatcher(p, absDir(dir))
	}
	rank := make(map[*load.Package]int, len(pkgs))
	for _, p := range pkgs {
		rank[p] = len(patterns)
		for i, m := range matchers {
			if m(p) {
				rank[p] = i
				break
			}
		}
	}
	out := slices.Clone(pkgs)
	slices.SortStableFunc(out, func(a, b *load.Package) int { return rank[a] - rank[b] })
	return out
}

func patternMatcher(pattern, dir string) func(*load.Package) bool {
	switch {
	case pattern == "all" || pattern == "std" || pattern == "cmd" || pattern == "tool":
		return func(*load.Package) bool { return true }
	case pattern == "." || pattern == ".." || pattern == "..." || strings.HasPrefix(pattern, "./") || strings.HasPrefix(pattern, "../") || filepath.IsAbs(pattern):
		base, wild := strings.CutSuffix(filepath.ToSlash(pattern), "/...")
		if pattern == "..." {
			base, wild = ".", true
		}
		root := filepath.Clean(base)
		if !filepath.IsAbs(root) {
			root = filepath.Join(dir, filepath.FromSlash(base))
		}
		return func(p *load.Package) bool {
			d := filepath.Clean(p.Dir)
			return d == root || wild && strings.HasPrefix(d, root+string(filepath.Separator))
		}
	}
	expr := strings.ReplaceAll(regexp.QuoteMeta(pattern), `\.\.\.`, `.*`)
	if rest, ok := strings.CutSuffix(expr, `/.*`); ok {
		expr = rest + `(/.*)?`
	}
	re := regexp.MustCompile("^" + expr + "$")
	return func(p *load.Package) bool { return re.MatchString(p.ImportPath) }
}
