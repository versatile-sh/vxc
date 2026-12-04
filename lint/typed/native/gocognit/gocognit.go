// Package gocognit is the gocognit analyzer of github.com/uudashr/gocognit v1.3.0, owned by vxc: it reports functions
// whose cognitive complexity is above the limit, with golangci-lint's gocognit settings and wording.
package gocognit

import (
	"fmt"
	"go/ast"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

// Analyzer reports what the hosted gocognit reports with empty settings.
var Analyzer = New(typedapi.GocognitSettings{})

// New returns the analyzer that reports the functions above the min-complexity limit, 30 when unset.
func New(s typedapi.GocognitSettings) *analysis.Analyzer {
	limit := limitOr(s.MinComplexity, 30)
	return &analysis.Analyzer{
		Name: "gocognit",
		Doc:  "reports functions whose cognitive complexity is above the limit, with golangci-lint's gocognit settings and wording",
		Run: func(pass *analysis.Pass) (any, error) {
			for _, f := range pass.Files {
				recursive := recursiveFuncs([]*ast.File{f})
				for _, decl := range f.Decls {
					fn, ok := decl.(*ast.FuncDecl)
					if !ok || ignored(fn) {
						continue
					}
					if c := complexity(fn, recursive[fn]); c > limit {
						pass.Reportf(fn.Pos(), "cognitive complexity %d of func `%s` is high (> %d)", c, funcName(fn), limit)
					}
				}
			}
			return nil, nil
		},
	}
}

// Configure builds the analyzer from the linters.settings.gocognit entry of the configuration.
func Configure(m map[string]any) (*analysis.Analyzer, error) {
	s, err := typedapi.DecodeSettings[typedapi.GocognitSettings]("gocognit", m)
	if err != nil {
		return nil, err
	}
	return New(s), nil
}

func limitOr(v *int, def int) int {
	if v == nil {
		return def
	}
	return *v
}

func ignored(fn *ast.FuncDecl) bool {
	if fn.Doc == nil {
		return false
	}
	for _, c := range fn.Doc.List {
		if c.Text == "//gocognit:ignore" {
			return true
		}
	}
	return false
}

func funcName(fn *ast.FuncDecl) string {
	if fn.Recv != nil && fn.Recv.NumFields() > 0 {
		return fmt.Sprintf("(%s).%s", recvString(fn.Recv.List[0].Type), fn.Name)
	}
	return fn.Name.Name
}

func recvString(recv ast.Expr) string {
	switch t := recv.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return "*" + recvString(t.X)
	case *ast.IndexExpr:
		return recvString(t.X)
	case *ast.IndexListExpr:
		return recvString(t.X)
	}
	return "BADRECV"
}
