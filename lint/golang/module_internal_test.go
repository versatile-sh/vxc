package golang

import (
	"math/rand/v2"
	"path/filepath"
	"strings"
	"testing"
)

func referenceRel(m Module, file string) (string, bool) {
	if m.Path == "" {
		return "", false
	}
	rel, err := filepath.Rel(m.Root, filepath.Dir(file))
	rel = filepath.ToSlash(rel)
	if err != nil || rel == ".." || strings.HasPrefix(rel, "../") {
		return "", false
	}
	if rel == "." {
		rel = ""
	}
	return rel, true
}

func TestModuleRelEqualsFilepathRel(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 6))
	parts := []string{"a", "b", "ab", "..", ".", "", "x.go", "a b"}
	roots := []string{"/", "/a", "/a/b", "/a/b/", "/a//b", "a", "a/b", "", ".", "/a/ab", "/a/b/.."}
	join := func(prefix string, n int) string {
		segs := make([]string, r.IntN(n+1))
		for i := range segs {
			segs[i] = parts[r.IntN(len(parts))]
		}
		return prefix + strings.Join(segs, "/")
	}
	for range 200000 {
		m := Module{Root: roots[r.IntN(len(roots))], Path: []string{"m", ""}[r.IntN(8)/7]}
		prefixes := []string{"/", "", "/a/b/", "/a/b", "/a/", m.Root + "/", m.Root}
		file := join(prefixes[r.IntN(len(prefixes))], 5)
		gr, gok := m.Rel(file)
		wr, wok := referenceRel(m, file)
		if gr != wr || gok != wok {
			t.Fatalf("Root %q Rel(%q) = %q, %v; filepath.Rel form %q, %v", m.Root, file, gr, gok, wr, wok)
		}
		wantPkg := ""
		switch {
		case !wok:
		case wr == "":
			wantPkg = m.Path
		default:
			wantPkg = m.Path + "/" + wr
		}
		if rel, pkg := m.Place(file); rel != wr || pkg != wantPkg || m.PkgPath(file) != wantPkg {
			t.Fatalf("Place(%q) = %q, %q; want %q, %q", file, rel, pkg, wr, wantPkg)
		}
	}
}

func BenchmarkModuleRel(b *testing.B) {
	m := Module{Root: "/home/user/work/kubernetes", Path: "k8s.io/kubernetes"}
	file := "/home/user/work/kubernetes/staging/src/k8s.io/apiserver/pkg/endpoints/handlers/negotiation/negotiate.go"
	b.ReportAllocs()
	for b.Loop() {
		m.Place(file)
	}
}
