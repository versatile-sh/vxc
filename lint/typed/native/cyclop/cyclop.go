// Package cyclop is the cyclop linter of github.com/bkielbasa/cyclop v1.2.3, owned by vxc: a function whose cyclomatic
// complexity is above max-complexity, and a package whose average complexity is above package-average.
package cyclop

import (
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

const defaultMaxComplexity = 10

// Analyzer reports what the hosted cyclop reports with its default settings.
var Analyzer = New(typedapi.CyclopSettings{})

// Configure builds the analyzer from a linters.settings.cyclop entry.
func Configure(m map[string]any) (*analysis.Analyzer, error) {
	s, err := typedapi.DecodeSettings[typedapi.CyclopSettings]("cyclop", m)
	if err != nil {
		return nil, err
	}
	return New(s), nil
}

// New builds the analyzer with the settings: a max-complexity of 0 or unset keeps 10, an unset package-average keeps 0.
func New(s typedapi.CyclopSettings) *analysis.Analyzer {
	maxComplexity := defaultMaxComplexity
	if s.MaxComplexity != nil {
		maxComplexity = *s.MaxComplexity
	}
	if maxComplexity == 0 {
		maxComplexity = defaultMaxComplexity
	}
	packageAverage := 0.0
	if s.PackageAverage != nil {
		packageAverage = *s.PackageAverage
	}
	return &analysis.Analyzer{
		Name: "cyclop",
		Doc:  "checks function and package cyclomatic complexity",
		Run: func(pass *analysis.Pass) (any, error) {
			return run(pass, maxComplexity, packageAverage)
		},
	}
}

func run(pass *analysis.Pass, maxComplexity int, packageAverage float64) (any, error) {
	var sum, count float64
	var pkgName string
	var pkgPos token.Pos

	for _, file := range pass.Files {
		ast.Inspect(file, func(node ast.Node) bool {
			funcDecl, ok := node.(*ast.FuncDecl)
			if !ok {
				if node == nil {
					return true
				}
				if file, ok := node.(*ast.File); ok {
					pkgName = file.Name.Name
					pkgPos = node.Pos()
				}
				return true
			}

			count++
			comp := complexity(funcDecl)
			sum += float64(comp)
			if comp > maxComplexity {
				pass.Reportf(node.Pos(), "calculated cyclomatic complexity for function %s is %d, max is %d", funcDecl.Name.Name, comp, maxComplexity)
			}

			return true
		})
	}

	if packageAverage > 0 {
		avg := sum / count
		if avg > packageAverage {
			pass.Reportf(pkgPos, "the average complexity for the package %s is %f, max is %f", pkgName, avg, packageAverage)
		}
	}

	return nil, nil
}

func complexity(fn *ast.FuncDecl) int {
	v := complexityVisitor{}
	ast.Walk(&v, fn)
	return v.complexity
}

type complexityVisitor struct {
	complexity int
}

func (v *complexityVisitor) Visit(n ast.Node) ast.Visitor {
	switch n := n.(type) {
	case *ast.FuncDecl, *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt, *ast.CaseClause, *ast.CommClause:
		v.complexity++
	case *ast.BinaryExpr:
		if n.Op == token.LAND || n.Op == token.LOR {
			v.complexity++
		}
	}
	return v
}
