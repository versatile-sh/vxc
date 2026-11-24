// Package noinit is the gochecknoinits linter of golangci-lint as a per-file syntax rule: no init functions.
package noinit

import (
	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/golang/shallow"

	vx "github.com/versatile-sh/vxc/parser/ast"
)

// Name is the rule name used in findings and in rule selection.
const Name = "no-init"

// Rule reports every package-level func init() with no receiver, in test files too, as golangci-lint does.
type Rule struct{ port.NoBodies }

// Name returns the rule name.
func (Rule) Name() string { return Name }

// SilentOnGenerated reports that Check finds nothing in a generated file.
func (Rule) SilentOnGenerated() bool { return true }

// Check runs the rule on one file; generated files are skipped, as golangci-lint's generated "strict" exclusion does.
func (r Rule) Check(f port.File, report port.Report) { r.CheckStore(shallow.FromAST(f), report) }

// CheckStore runs Check on the node store.
func (Rule) CheckStore(t shallow.Tree, report port.Report) bool {
	if t.Generated() {
		return true
	}
	s := t.Store
	for _, d := range s.Root(1).Decls() {
		if s.Kind[d] != vx.KindFuncDecl {
			continue
		}
		fn := s.FuncDecl(d)
		if name, _ := t.Ident(fn.Name()); string(name) == "init" && (fn.Recv() == 0 || len(s.FieldList(fn.Recv()).List()) == 0) {
			report(t.Tok(fn.Tok()), "don't use `init` function")
		}
	}
	return true
}
