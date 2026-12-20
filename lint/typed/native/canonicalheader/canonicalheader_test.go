package canonicalheader_test

import (
	"go/ast"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/versatile-sh/vxc/lint/typed/native/canonicalheader"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

func TestMissingAssignedSelector(t *testing.T) {
	t.Parallel()

	dir, cleanup, err := analysistest.WriteFiles(map[string]string{
		"missingselector/missingselector.go": `package missingselector

import "net/http"

func _() {
	h := http.Header{}
	get := h.Get
	get("X-HEADER")
	h.Get("X-HEADER") // want "use \"X-Header\" instead of \"X-HEADER\""
}
`,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cleanup)

	a := canonicalheader.New(typedapi.CanonicalheaderSettings{UseDefaultExclusions: true})
	run := a.Run
	var missingSelectors int
	a.Run = func(pass *analysis.Pass) (any, error) {
		for _, file := range pass.Files {
			ast.Inspect(file, func(n ast.Node) bool {
				assign, ok := n.(*ast.AssignStmt)
				if !ok {
					return true
				}
				for _, rhs := range assign.Rhs {
					if selector, ok := rhs.(*ast.SelectorExpr); ok {
						selector.Sel = nil
						missingSelectors++
					}
				}
				return false
			})
		}
		return run(pass)
	}

	analysistest.Run(t, dir, a, "missingselector")
	if missingSelectors != 1 {
		t.Fatalf("missingSelectors = %d, want 1", missingSelectors)
	}
}
