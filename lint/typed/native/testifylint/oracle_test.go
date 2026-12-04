package testifylint

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

func canonicalFindings(results []*analysistest.Result) []string {
	var out []string
	for _, r := range results {
		fset := r.Pass.Fset
		for _, d := range r.Diagnostics {
			p := fset.Position(d.Pos)
			out = append(out, fmt.Sprintf("%s:%d:%d %s", filepath.Base(p.Filename), p.Line, p.Column, d.Message))
			for _, f := range d.SuggestedFixes {
				out = append(out, "  fix: "+f.Message)
				for _, e := range f.TextEdits {
					s, end := fset.Position(e.Pos), fset.Position(e.End)
					out = append(out, fmt.Sprintf("    edit %s:%d-%d %q", filepath.Base(s.Filename), s.Offset, end.Offset, e.NewText))
				}
			}
		}
	}
	slices.Sort(out)
	return out
}

func requireSameFindings(t *testing.T, native, hosted *analysis.Analyzer, dir, pkg string) {
	t.Helper()
	got := canonicalFindings(analysistest.Run(t, dir, native, pkg))
	want := canonicalFindings(analysistest.Run(t, dir, hosted, pkg))
	if len(want) == 0 {
		t.Fatalf("%s: the hosted analyzer reports nothing", pkg)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("%s: native findings or fixes differ from hosted\nnative:\n%v\nhosted:\n%v", pkg, got, want)
	}
}
