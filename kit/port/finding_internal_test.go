package port

import (
	"fmt"
	"go/token"
	"math/rand/v2"
	"slices"
	"testing"
)

func randomFindings(r *rand.Rand, n, files, lines int) []Finding {
	out := make([]Finding, n)
	for i := range out {
		out[i] = Finding{
			Pos:      token.Position{Filename: fmt.Sprintf("/work/repo/pkg%03d/file%03d.go", r.IntN(files)/10, r.IntN(files)), Line: 1 + r.IntN(lines), Column: 1 + r.IntN(3), Offset: i},
			Rule:     []string{"doc-comment", "adr-ref", "no-init", "forbid-call"}[r.IntN(4)],
			Message:  []string{"a", "b", "c"}[r.IntN(3)],
			Package:  []string{"", "", "p"}[r.IntN(3)],
			Severity: Severity(r.IntN(2)),
		}
	}
	return out
}

func BenchmarkSortFindings(b *testing.B) {
	in := randomFindings(rand.New(rand.NewPCG(1, 2)), 68000, 5000, 3000)
	work := make([]Finding, len(in))
	b.ReportAllocs()
	for b.Loop() {
		copy(work, in)
		SortFindings(work)
	}
}

func BenchmarkUniqByLine(b *testing.B) {
	in := randomFindings(rand.New(rand.NewPCG(1, 2)), 68000, 5000, 3000)
	SortFindings(in)
	work := make([]Finding, len(in))
	b.ReportAllocs()
	for b.Loop() {
		copy(work, in)
		UniqByLine(work)
	}
}

func referenceUniq(fs []Finding) []Finding {
	type key struct {
		file string
		line int
	}
	best := map[key]int{}
	for i, f := range fs {
		k := key{f.Pos.Filename, f.Pos.Line}
		if j, ok := best[k]; !ok || f.Rule < fs[j].Rule {
			best[k] = i
		}
	}
	out := fs[:0:0]
	for i, f := range fs {
		if best[key{f.Pos.Filename, f.Pos.Line}] == i {
			out = append(out, f)
		}
	}
	return out
}

func TestUniqByLineEqualsTheReferenceOnSortedAndUnsortedInput(t *testing.T) {
	r := rand.New(rand.NewPCG(31, 32))
	for _, n := range []int{0, 1, 2, 3, 12, 50, 500, 5000} {
		for _, files := range []int{1, 3, 200} {
			in := randomFindings(r, n, files, 5)
			for _, sorted := range []bool{false, true} {
				if sorted {
					SortFindings(in)
				}
				want := referenceUniq(in)
				if got := UniqByLine(slices.Clone(in)); !slices.Equal(got, want) || (got == nil) != (want == nil) {
					t.Fatalf("n=%d files=%d sorted=%v: %d findings, reference %d", n, files, sorted, len(got), len(want))
				}
			}
		}
	}
}
