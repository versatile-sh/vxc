// Package noinit is the gochecknoinits linter of golangci-lint as a per-file syntax rule: no init functions.
package noinit

import (
	"go/ast"

	"github.com/versatile-sh/go-versatile/port"
)

// Name is the rule name used in findings and in rule selection.
const Name = "no-init"

// Rule reports every package-level func init() with no receiver, in test files too, as golangci-lint does.
type Rule struct{ port.NoBodies }

// Name returns the rule name.
func (Rule) Name() string { return Name }

// Check runs the rule on one file; generated files are skipped, as golangci-lint's generated "strict" exclusion does.
func (Rule) Check(f port.File, report port.Report) {
	if ast.IsGenerated(f.AST) {
		return
	}
	for _, d := range f.AST.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Name.Name == "init" && fn.Recv.NumFields() == 0 {
			report(fn.Pos(), "don't use `init` function")
		}
	}
}
