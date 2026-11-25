// Package blankassign is the dogsled linter of golangci-lint as a per-file syntax rule: assignments with too many blank identifiers.
package blankassign

import (
	"go/ast"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/golang/shallow"
	"github.com/versatile-sh/vxc/lint/rules/internal/hotpath"
	"github.com/versatile-sh/vxc/parser/scan"

	vx "github.com/versatile-sh/vxc/parser/ast"
)

// Name is the rule name used in findings and in rule selection.
const Name = "blank-assign"

// DefaultMax is the default of max-blank-identifiers, that of golangci-lint's dogsled.
const DefaultMax = 2

// Options configures the rule: MaxBlankIdentifiers is the most blank identifiers an assignment may hold; nil keeps the default.
// A negative value is accepted, as golangci-lint's run accepts it, and reports every assignment in scope.
type Options struct {
	MaxBlankIdentifiers *int64 `yaml:"max-blank-identifiers"`
}

// Rule reports an assignment directly in a function body that holds more blank identifiers than max-blank-identifiers (2 by default).
// Nested blocks and literals are not read; the zero value has the default and Configure returns a copy with the options.
type Rule struct {
	max int64
	set bool
}

// Configure returns a copy of the rule with the options applied.
func (r Rule) Configure(o Options) Rule {
	r.max, r.set = DefaultMax, true
	if o.MaxBlankIdentifiers != nil {
		r.max = *o.MaxBlankIdentifiers
	}
	return r
}

func (r Rule) limit() int64 {
	if !r.set {
		return DefaultMax
	}
	return r.max
}

// Name returns the rule name.
func (Rule) Name() string { return Name }

// SilentOnGenerated reports that Check finds nothing in a generated file.
func (Rule) SilentOnGenerated() bool { return true }

// Check runs the rule on one file; generated files are skipped, as golangci-lint's generated "strict" exclusion does.
func (r Rule) Check(f port.File, report port.Report) { r.CheckStore(shallow.FromAST(f), report) }

// CheckStore runs the rule on the node store of one file; a lazy store asks for its bodies only when one can hold a finding.
func (r Rule) CheckStore(t shallow.Tree, report port.Report) bool {
	if t.Generated() {
		return true
	}
	limit := r.limit()
	if !t.Full {
		return !mayReport(t, limit)
	}
	st := t.Store
	for _, d := range st.Root(1).Decls() {
		if st.Kind[d] != vx.KindFuncDecl || st.FuncDecl(d).Body() == 0 {
			continue
		}
		for _, s := range st.BlockStmt(st.FuncDecl(d).Body()).List() {
			if st.Kind[s] != vx.KindAssignStmt {
				continue
			}
			lhs := st.AssignStmt(s).Lhs()
			if len(lhs) == 0 {
				continue
			}
			if n := blanks(t, lhs); int64(n) > limit {
				report(hotpath.Start(t, lhs[0]), "declaration has %d blank identifiers", n)
			}
		}
	}
	return true
}

func mayReport(t shallow.Tree, limit int64) bool {
	st := t.Store
	for _, d := range st.Root(1).Decls() {
		if st.Kind[d] != vx.KindFuncDecl || st.FuncDecl(d).Body() == 0 {
			continue
		}
		if limit < 0 {
			return true
		}
		b := st.BlockStmt(st.FuncDecl(d).Body())
		if int64(countBlanks(t, b.Tok(), b.Rbrace())) > limit {
			return true
		}
	}
	return false
}

var blankUses = []port.Use{{Match: isBlank}}

// Bodies asks for the bodies that hold a blank identifier, the only ones with an assignment this rule can report,
// or for all of them when a negative limit makes every assignment a finding.
func (r Rule) Bodies(f port.File) port.Need {
	if ast.IsGenerated(f.AST) {
		return port.Need{}
	}
	if r.limit() < 0 {
		return port.Need{All: true}
	}
	return port.Need{Uses: blankUses}
}

func isBlank(name []byte) bool { return len(name) == 1 && name[0] == '_' }

func countBlanks(t shallow.Tree, from, to uint32) int {
	kinds, n := t.Store.TokKind, 0
	for tok := from; tok < to && int(tok) < len(kinds); tok++ {
		if kinds[tok] == scan.Ident && isBlank(t.Store.TokText(tok)) {
			n++
		}
	}
	return n
}

func blanks(t shallow.Tree, lhs []vx.NodeID) int {
	n := 0
	for _, x := range lhs {
		if t.Store.Kind[x] != vx.KindIdent {
			continue
		}
		if name, _ := t.Ident(x); isBlank(name) {
			n++
		}
	}
	return n
}
