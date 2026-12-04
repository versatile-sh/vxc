// Package clickhouselint is vxc's own port of golangci-lint's clickhouselint linter: the chbatchclosecheck and
// chrowserrcheck analyzers of ClickHouse/clickhouse-go-linter, with the same findings and messages.
package clickhouselint

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer is clickhouselint, the ClickHouse driver batch and rows checks, with golangci-lint's default settings.
var Analyzer = &analysis.Analyzer{
	Name:     "clickhouselint",
	Doc:      "reports ClickHouse driver batches not closed and rows whose Err is not checked, with golangci-lint's clickhouselint wording",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

type sink struct {
	pass  *analysis.Pass
	check string
}

func (s sink) reportf(pos token.Pos, format string, args ...any) {
	s.pass.Report(analysis.Diagnostic{Pos: pos, Message: s.check + ": " + fmt.Sprintf(format, args...)})
}

func run(pass *analysis.Pass) (any, error) {
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	insp.Preorder([]ast.Node{(*ast.FuncDecl)(nil), (*ast.FuncLit)(nil)}, func(n ast.Node) {
		var body *ast.BlockStmt
		switch fn := n.(type) {
		case *ast.FuncDecl:
			body = fn.Body
		case *ast.FuncLit:
			body = fn.Body
		}
		if body == nil {
			return
		}
		checkBatches(pass, body)
		checkRows(pass, body)
	})
	return nil, nil
}

func identName(expr ast.Expr) string {
	if id, ok := expr.(*ast.Ident); ok {
		return id.Name
	}
	return ""
}

func isChObj(pass *analysis.Pass, expr ast.Expr, name string) bool {
	named, ok := pass.TypesInfo.TypeOf(expr).(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return false
	}
	return named.Obj().Pkg().Path() == "github.com/ClickHouse/clickhouse-go/v2/lib/driver" && named.Obj().Name() == name
}

func skipNestedFuncLits(body *ast.BlockStmt, n ast.Node) bool {
	if n == nil {
		return false
	}
	if _, ok := n.(*ast.FuncLit); ok && n != body {
		return false
	}
	return true
}
