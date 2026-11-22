// Package adrref is the adrref rule of go-lint (MIT, see NOTICE) as a per-file syntax rule: design-record ids and
// record-folder paths in Go comments and string literals.
package adrref

import (
	"go/ast"
	"go/token"
	"regexp"

	"github.com/versatile-sh/go-versatile/port"
)

// Name is the rule name used in findings and in rule selection.
const Name = "adrref"

const message = "design-record reference in code: state the behaviour, keep the record outside the repository"

var pattern = regexp.MustCompile(`(?i)(\badr[- ]?[0-9]+|(^|[^a-z0-9_])adrs?/)`)

// Rule reports design-record ids and record-folder paths in comments and string literals, tests included.
type Rule struct{}

// Name returns the rule name.
func (Rule) Name() string { return Name }

// Check runs the rule on one file; generated files are skipped.
func (Rule) Check(f port.File, report port.Report) {
	if ast.IsGenerated(f.AST) {
		return
	}
	for _, cg := range f.AST.Comments {
		for _, c := range cg.List {
			if pattern.MatchString(c.Text) {
				report(c.Pos(), message)
			}
		}
	}
	ast.Inspect(f.AST, func(n ast.Node) bool {
		if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING && pattern.MatchString(lit.Value) {
			report(lit.Pos(), message)
		}
		return true
	})
}
