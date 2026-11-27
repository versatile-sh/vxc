package unqueryvet

import (
	"go/ast"
	"go/token"
	"strings"

	"golang.org/x/tools/go/analysis"
)

type stringConcatAnalyzer struct {
	pass *analysis.Pass
	cfg  *unqueryvetSettings
}

func newStringConcatAnalyzer(pass *analysis.Pass, cfg *unqueryvetSettings) *stringConcatAnalyzer {
	return &stringConcatAnalyzer{
		pass: pass,
		cfg:  cfg,
	}
}

func (sca *stringConcatAnalyzer) analyzeBinaryExpr(expr *ast.BinaryExpr) bool {

	if expr.Op != token.ADD {
		return false
	}

	parts := sca.extractStringParts(expr)
	if len(parts) == 0 {
		return false
	}

	combined := strings.Join(parts, "")
	if combined == "" {
		return false
	}

	normalized := normalizeSQLQuery("\"" + combined + "\"")
	return isSelectStarQuery(normalized, sca.cfg)
}

func (sca *stringConcatAnalyzer) extractStringParts(expr ast.Expr) []string {
	var parts []string

	switch e := expr.(type) {
	case *ast.BasicLit:

		if e.Kind == token.STRING {

			value := strings.Trim(e.Value, "`\"")
			parts = append(parts, value)
		}
	case *ast.BinaryExpr:

		if e.Op == token.ADD {
			parts = append(parts, sca.extractStringParts(e.X)...)
			parts = append(parts, sca.extractStringParts(e.Y)...)
		}
	case *ast.Ident:

		if e.Obj != nil && e.Obj.Kind == ast.Con {
			if valueSpec, ok := e.Obj.Decl.(*ast.ValueSpec); ok {
				for _, value := range valueSpec.Values {
					if lit, ok := value.(*ast.BasicLit); ok && lit.Kind == token.STRING {
						strValue := strings.Trim(lit.Value, "`\"")
						parts = append(parts, strValue)
					}
				}
			}
		}
	case *ast.ParenExpr:

		parts = append(parts, sca.extractStringParts(e.X)...)
	}

	return parts
}

func checkConcatenation(pass *analysis.Pass, expr *ast.BinaryExpr, cfg *unqueryvetSettings) bool {
	analyzer := newStringConcatAnalyzer(pass, cfg)
	return analyzer.analyzeBinaryExpr(expr)
}
