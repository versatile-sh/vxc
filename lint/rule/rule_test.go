package rule_test

import (
	"go/token"
	"go/types"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/rule"
	"github.com/versatile-sh/vxc/lint/typed/native/s1000"
)

var walkAnalyzer = &analysis.Analyzer{Name: "walk"}

func TestTypedAnalyzerKeepsMetadataAndRequires(t *testing.T) {
	a := rule.Typed{Name: "X1", Doc: "doc", URL: "https://example.test/X1", Requires: []*analysis.Analyzer{walkAnalyzer}, Run: func(*rule.Pass) error { return nil }}.Analyzer()
	if a.Name != "X1" || a.Doc != "doc" || a.URL != "https://example.test/X1" {
		t.Fatalf("metadata = %q %q %q", a.Name, a.Doc, a.URL)
	}
	if len(a.Requires) != 1 || a.Requires[0] != walkAnalyzer {
		t.Fatalf("Requires = %v, want only the walk analyzer", a.Requires)
	}
}

func TestTypedRunForwardsPackageResultAndReports(t *testing.T) {
	var got *rule.Pass
	fset := token.NewFileSet()
	pkg := types.NewPackage("example.com/p", "p")
	walk := inspector.New(nil)
	a := rule.Typed{Name: "X2", Requires: []*analysis.Analyzer{walkAnalyzer}, Run: func(p *rule.Pass) error {
		got = p
		p.Report(rule.Diagnostic{Pos: 1, Message: "found"})
		return nil
	}}.Analyzer()
	var reported []analysis.Diagnostic
	upstream := &analysis.Pass{
		Fset:      fset,
		Pkg:       pkg,
		TypesInfo: &types.Info{},
		ResultOf:  map[*analysis.Analyzer]any{walkAnalyzer: walk},
		Report:    func(d analysis.Diagnostic) { reported = append(reported, d) },
	}
	if _, err := a.Run(upstream); err != nil {
		t.Fatal(err)
	}
	if got == nil || got.Fset != fset || got.Pkg != pkg || got.Result(walkAnalyzer) != walk || got.Analysis() != upstream {
		t.Fatalf("Pass = %+v, want the upstream package, its required result and the upstream pass", got)
	}
	if len(reported) != 1 || reported[0].Message != "found" {
		t.Fatalf("reported = %v, want the one finding forwarded", reported)
	}
}

func TestS1000AnalyzerMetadata(t *testing.T) {
	a := s1000.Analyzer
	if a.Name != "S1000" || a.URL != "https://staticcheck.dev/docs/checks/#S1000" || len(a.Requires) != 1 || a.Requires[0].Name != "inspect" {
		t.Fatalf("S1000 analyzer = %q %q %v", a.Name, a.URL, a.Requires)
	}
}
