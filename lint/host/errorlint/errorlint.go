// Package errorlint hosts go-errorlint under golangci-lint's errorlint name, settings and wording.
package errorlint

import (
	"go/ast"
	"go/types"
	"reflect"
	"sort"
	"sync"

	"codeberg.org/polyfloyd/go-errorlint/errorlint"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/host/internal/shared"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

var errorlintSeed sync.Once

func errorlintPairs(in []typedapi.ErrorlintAllowed) []errorlint.AllowPair {
	out := make([]errorlint.AllowPair, 0, len(in))
	for _, p := range in {
		out = append(out, errorlint.AllowPair{Err: p.Err, Fun: p.Fun})
	}
	return out
}

// Linter builds the hosted errorlint from its golangci-lint settings.
func Linter(s typedapi.ErrorlintSettings) (*analysis.Analyzer, error) {
	errorlintSeed.Do(func() { errorlint.NewAnalyzer() })
	allow := newErrorlintAllow(s)
	errorf, multi, asserts, comparison := shared.Or(s.Errorf, true), shared.Or(s.ErrorfMulti, true), shared.Or(s.Asserts, true), shared.Or(s.Comparison, true)
	return &analysis.Analyzer{
		Name:       "errorlint",
		Doc:        "reports error comparisons, assertions and fmt.Errorf calls that break on wrapped errors, with golangci-lint's errorlint settings",
		ResultType: reflect.TypeFor[struct{}](),
		Run: func(pass *analysis.Pass) (any, error) {
			var lints []analysis.Diagnostic
			info := errorlintInfo(pass)
			if comparison {
				lints = append(lints, allow.filter(info, errorlint.LintErrorComparisons(info))...)
			}
			if asserts {
				lints = append(lints, errorlint.LintErrorTypeAssertions(pass.Fset, info)...)
			}
			if errorf {
				lints = append(lints, errorlint.LintFmtErrorfCalls(pass.Fset, *pass.TypesInfo, multi)...)
			}
			sort.Sort(errorlint.ByPosition(lints))
			for _, d := range lints {
				pass.Report(d)
			}
			return struct{}{}, nil
		},
	}, nil
}

func errorlintInfo(pass *analysis.Pass) *errorlint.TypesInfoExt {
	parent := map[ast.Node]ast.Node{}
	for _, f := range pass.Files {
		stack := []ast.Node{f}
		ast.Inspect(f, func(n ast.Node) bool {
			parent[n] = stack[len(stack)-1]
			if n == nil {
				stack = stack[:len(stack)-1]
			} else {
				stack = append(stack, n)
			}
			return true
		})
	}
	idents := map[types.Object][]*ast.Ident{}
	for id, obj := range pass.TypesInfo.Defs {
		idents[obj] = append(idents[obj], id)
	}
	for id, obj := range pass.TypesInfo.Uses {
		idents[obj] = append(idents[obj], id)
	}
	return &errorlint.TypesInfoExt{Pass: pass, NodeParent: parent, IdentifiersForObject: idents}
}
