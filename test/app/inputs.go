package app

import (
	"context"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	"golang.org/x/mod/modfile"

	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/gitdiff"
)

var (
	openAt = sync.OnceValue(func() *regexp.Regexp {
		return regexp.MustCompile(`^(?:os\.(?:Open|OpenFile|ReadFile|ReadDir|Stat|Lstat|DirFS)|ioutil\.(?:ReadFile|ReadDir))\(\s*("(?:[^"\\]|\\.)*"|` + "`[^`]*`" + `)`)
	})
	pathsAt = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`^Paths:\s*\[\]string\{([^}]*)\}`) })
	joinAt  = sync.OnceValue(func() *regexp.Regexp {
		return regexp.MustCompile(`^filepath\.Join\(((?:\s*"(?:[^"\\]|\\.)*"\s*,?)+)\)`)
	})
	quoted    = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`"(?:[^"\\]|\\.)*"`) })
	minPruned = 17
)

func testInputs(universe []*load.Package) map[string][]string {
	out := map[string][]string{}
	for _, p := range universe {
		for _, abs := range literalFiles(p) {
			if !slices.Contains(out[abs], p.ImportPath) {
				out[abs] = append(out[abs], p.ImportPath)
			}
		}
	}
	return out
}

func literalFiles(p *load.Package) []string {
	var out []string
	for _, f := range slices.Concat(p.TestGoFiles, p.XTestGoFiles) {
		src, err := os.ReadFile(filepath.Join(p.Dir, f))
		if err != nil {
			continue
		}
		for _, lit := range literalPaths(string(src)) {
			out = append(out, filepath.Clean(filepath.Join(p.Dir, filepath.FromSlash(lit))))
		}
	}
	return out
}

func wordByte(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func nextToken(src string, from int, tok string) int {
	for from <= len(src) {
		i := strings.Index(src[from:], tok)
		if i < 0 {
			return -1
		}
		i += from
		if i == 0 || !wordByte(src[i-1]) {
			return i
		}
		from = i + 1
	}
	return -1
}

func anchoredMatches(src string, re *regexp.Regexp, toks ...string) [][]string {
	next := make([]int, len(toks))
	for i, t := range toks {
		next[i] = nextToken(src, 0, t)
	}
	var out [][]string
	end := 0
	for {
		best := -1
		for i, n := range next {
			if n >= 0 && n < end {
				next[i] = nextToken(src, end, toks[i])
				n = next[i]
			}
			if n >= 0 && (best < 0 || n < next[best]) {
				best = i
			}
		}
		if best < 0 {
			return out
		}
		at := next[best]
		if m := re.FindStringSubmatch(src[at:]); m != nil {
			out = append(out, m)
			end = at + len(m[0])
		} else {
			end = at + 1
		}
		next[best] = nextToken(src, max(end, at+1), toks[best])
	}
}

func literalPaths(src string) []string {
	var out []string
	for _, m := range anchoredMatches(src, openAt(), "os.", "ioutil.") {
		if s, err := strconv.Unquote(m[1]); err == nil && s != "" && !filepath.IsAbs(s) {
			out = append(out, s)
		}
	}
	for _, m := range anchoredMatches(src, pathsAt(), "Paths:") {
		for _, q := range quoted().FindAllString(m[1], -1) {
			if p, err := strconv.Unquote(q); err == nil && p != "" && !filepath.IsAbs(p) {
				out = append(out, p)
			}
		}
	}
	for _, m := range anchoredMatches(src, joinAt(), "filepath.Join(") {
		var parts []string
		for _, q := range quoted().FindAllString(m[1], -1) {
			if s, err := strconv.Unquote(q); err == nil {
				parts = append(parts, s)
			}
		}
		if len(parts) > 0 && !filepath.IsAbs(parts[0]) {
			out = append(out, filepath.Join(parts...))
		}
	}
	return out
}

func bumps(ctx context.Context, diff gitdiff.Diff) map[string][]string {
	out := map[string][]string{}
	for _, c := range diff.Changes {
		if filepath.Base(c.Path) != "go.mod" || c.Deleted {
			continue
		}
		rel, err := filepath.Rel(diff.Root, c.Path)
		if err != nil {
			continue
		}
		old, err := gitdiff.Show(ctx, diff.Root, diff.Rev, rel)
		if err != nil {
			continue
		}
		cur, err := os.ReadFile(c.Path)
		if err != nil {
			continue
		}
		if mods, ok := requireOnly([]byte(old), cur); ok {
			out[c.Path] = mods
		}
	}
	return out
}

func requireOnly(before, after []byte) ([]string, bool) {
	a, errA := modfile.Parse("go.mod", before, nil)
	b, errB := modfile.Parse("go.mod", after, nil)
	if errA != nil || errB != nil || a.Module == nil || b.Module == nil || a.Go == nil || b.Go == nil {
		return nil, false
	}
	minor, err := strconv.Atoi(strings.Split(strings.TrimPrefix(b.Go.Version, "1."), ".")[0])
	if err != nil || minor < minPruned || a.Module.Mod != b.Module.Mod || a.Go.Version != b.Go.Version || toolchain(a) != toolchain(b) {
		return nil, false
	}
	if !slices.EqualFunc(a.Replace, b.Replace, func(x, y *modfile.Replace) bool { return x.Old == y.Old && x.New == y.New }) ||
		!slices.EqualFunc(a.Exclude, b.Exclude, func(x, y *modfile.Exclude) bool { return x.Mod == y.Mod }) {
		return nil, false
	}
	versions := func(f *modfile.File) map[string]string {
		m := map[string]string{}
		for _, r := range f.Require {
			m[r.Mod.Path] = r.Mod.Version
		}
		return m
	}
	va, vb := versions(a), versions(b)
	changed := []string{}
	for _, p := range slices.Sorted(maps.Keys(vb)) {
		if va[p] != vb[p] {
			changed = append(changed, p)
		}
	}
	for p := range va {
		if _, ok := vb[p]; !ok {
			changed = append(changed, p)
		}
	}
	return changed, true
}

func toolchain(f *modfile.File) string {
	if f.Toolchain == nil {
		return ""
	}
	return f.Toolchain.Name
}
