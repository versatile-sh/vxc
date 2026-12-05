package zerologlint_test

import (
	"slices"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/versatile-sh/vxc/lint/typed/native/zerologlint"
)

func TestGolangciFindings(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), zerologlint.Analyzer, "a", "wrap", "user", "clean")
}

func TestFindingsAreReportedInPositionOrder(t *testing.T) {
	for range 5 {
		for _, r := range analysistest.Run(t, analysistest.TestData(), zerologlint.Analyzer, "a") {
			if !slices.IsSortedFunc(r.Diagnostics, func(a, b analysis.Diagnostic) int { return int(a.Pos - b.Pos) }) {
				t.Fatalf("%s: findings out of position order, so a max-same-issues cap would keep a random subset", r.Pass.Pkg.Path())
			}
		}
	}
}
