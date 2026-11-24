package engine_test

import (
	"fmt"
	"go/token"
	"math/rand/v2"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/engine"
	"github.com/versatile-sh/vxc/kit/port"
)

func referenceOncePerPackage(sorted []port.Finding) []port.Finding {
	type key struct{ dir, pkg, rule, message string }
	test := func(f port.Finding) bool { return strings.HasSuffix(f.Pos.Filename, "_test.go") }
	keyOf := func(f port.Finding) key { return key{filepath.Dir(f.Pos.Filename), f.Package, f.Rule, f.Message} }
	best := map[key]int{}
	for i, f := range sorted {
		if j, ok := best[keyOf(f)]; f.Package != "" && (!ok || test(sorted[j]) && !test(f)) {
			best[keyOf(f)] = i
		}
	}
	var out []port.Finding
	for i, f := range sorted {
		if f.Package == "" || best[keyOf(f)] == i {
			out = append(out, f)
		}
	}
	return out
}

func manyFindings(r *rand.Rand, n, packages int) []port.Finding {
	out := make([]port.Finding, n)
	for i := range out {
		file := fmt.Sprintf("/work/repo/pkg%03d/file%d.go", r.IntN(30), r.IntN(5))
		if r.IntN(3) == 0 {
			file = strings.TrimSuffix(file, ".go") + "_test.go"
		}
		pkg := ""
		if packages > 0 && r.IntN(3) == 0 {
			pkg = fmt.Sprintf("p%d", r.IntN(packages))
		}
		out[i] = port.Finding{Pos: token.Position{Filename: file, Line: i}, Rule: []string{"a", "b"}[r.IntN(2)], Message: []string{"m", "n"}[r.IntN(2)], Package: pkg}
	}
	return out
}

func TestOncePerPackageEqualsTheReference(t *testing.T) {
	r := rand.New(rand.NewPCG(41, 42))
	for _, n := range []int{0, 1, 2, 20, 500, 5000} {
		for _, packages := range []int{0, 1, 4} {
			in := manyFindings(r, n, packages)
			want := referenceOncePerPackage(in)
			if got := engine.OncePerPackage(slices.Clone(in)); !slices.Equal(got, want) || (got == nil) != (want == nil) {
				t.Fatalf("n=%d packages=%d: %d findings, reference %d", n, packages, len(got), len(want))
			}
		}
	}
}

func BenchmarkOncePerPackage(b *testing.B) {
	in := manyFindings(rand.New(rand.NewPCG(1, 2)), 68000, 0)
	work := make([]port.Finding, len(in))
	b.ReportAllocs()
	for b.Loop() {
		copy(work, in)
		engine.OncePerPackage(work)
	}
}
