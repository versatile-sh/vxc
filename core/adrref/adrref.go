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
const Name = "adr-ref"

const message = "design-record reference in code: state the behaviour, keep the record outside the repository"

var pattern = regexp.MustCompile(`(?i)(\badr[- ]?[0-9]+|(^|[^a-z0-9_])adrs?/)`)

// Rule reports design-record ids and record-folder paths in comments and string literals, tests included.
type Rule struct{}

// Name returns the rule name.
func (Rule) Name() string { return Name }

// Check runs the rule on one file; generated files are skipped, and so is a file whose source has no "adr" at all.
func (Rule) Check(f port.File, report port.Report) {
	if ast.IsGenerated(f.AST) || (f.Src != nil && !hasADR(f.Src)) {
		return
	}
	for _, cg := range f.AST.Comments {
		for _, c := range cg.List {
			if matches(c.Text) {
				report(c.Pos(), message)
			}
		}
	}
	ast.Inspect(f.AST, func(n ast.Node) bool {
		if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING && matches(lit.Value) {
			report(lit.Pos(), message)
		}
		return true
	})
}

// Bodies asks for the bodies that hold a string literal with "adr" in it, the only text in a body the rule reads.
func (Rule) Bodies(f port.File) port.Need {
	if ast.IsGenerated(f.AST) {
		return port.Need{}
	}
	return port.Need{Literal: hasADR[[]byte]}
}

func matches(s string) bool {
	return hasADR(s) && pattern.MatchString(s)
}

func hasADR[T string | []byte](s T) bool {
	for i := 0; i+2 < len(s); i++ {
		if s[i]|0x20 == 'a' && s[i+1]|0x20 == 'd' && s[i+2]|0x20 == 'r' {
			return true
		}
	}
	return false
}
