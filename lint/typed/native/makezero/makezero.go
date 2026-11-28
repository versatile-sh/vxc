// Package makezero is the makezero linter of github.com/ashanbrown/makezero/v2, owned and changed by vxc: an append to a
// slice made with a non-zero length, and with golangci-lint's always setting any such make.
package makezero

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/printer"
	"go/token"
	"go/types"
	"io"
	"os"
	"regexp"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

// Analyzer reports what the hosted makezero reports with golangci-lint's default settings.
var Analyzer = New(typedapi.MakezeroSettings{})

// New returns the analyzer for the given settings.
func New(s typedapi.MakezeroSettings) *analysis.Analyzer {
	a := analyzer{always: s.Always}
	return &analysis.Analyzer{
		Name: "makezero",
		Doc:  "detect unintended non-empty slice initializations",
		Run:  a.runAnalysis,
	}
}

// Configure builds the analyzer from a linters.settings.makezero entry.
func Configure(m map[string]any) (*analysis.Analyzer, error) {
	s, err := typedapi.DecodeSettings[typedapi.MakezeroSettings]("makezero", m)
	if err != nil {
		return nil, err
	}
	return New(s), nil
}

type analyzer struct {
	always bool
}

func (a *analyzer) runAnalysis(pass *analysis.Pass) (interface{}, error) {
	linter := newLinter(a.always)
	nodes := make([]ast.Node, 0, len(pass.Files))
	for _, f := range pass.Files {
		nodes = append(nodes, f)
	}
	issues, err := linter.Run(pass.Fset, pass.TypesInfo, nodes...)
	if err != nil {
		return nil, err
	}
	reportIssues(pass, issues)
	return nil, nil
}

func reportIssues(pass *analysis.Pass, issues []issue) {
	for _, i := range issues {
		diag := analysis.Diagnostic{
			Pos:      i.Pos(),
			Message:  i.Details(),
			Category: "restriction",
		}
		pass.Report(diag)
	}
}

type uniqDecl struct {
	varName string
	decl    interface{}
}

type issue interface {
	Details() string
	Pos() token.Pos
	Position() token.Position
	String() string
}

type appendIssue struct {
	name     string
	pos      token.Pos
	position token.Position
}

func (a appendIssue) Details() string {
	return fmt.Sprintf("append to slice `%s` with non-zero initialized length", a.name)
}

func (a appendIssue) Pos() token.Pos {
	return a.pos
}

func (a appendIssue) Position() token.Position {
	return a.position
}

func (a appendIssue) String() string { return toString(a) }

type mustHaveNonZeroInitLenIssue struct {
	name     string
	pos      token.Pos
	position token.Position
}

func (i mustHaveNonZeroInitLenIssue) Details() string {
	return fmt.Sprintf("slice `%s` does not have non-zero initial length", i.name)
}

func (i mustHaveNonZeroInitLenIssue) Pos() token.Pos {
	return i.pos
}

func (i mustHaveNonZeroInitLenIssue) Position() token.Position {
	return i.position
}

func (i mustHaveNonZeroInitLenIssue) String() string { return toString(i) }

func toString(i issue) string {
	return fmt.Sprintf("%s at %s", i.Details(), i.Position())
}

type visitor struct {
	initLenMustBeZero bool

	comments []*ast.CommentGroup
	info     *types.Info

	nonZeroLengthSliceDecls map[uniqDecl]struct{}
	fset                    *token.FileSet
	issues                  []issue
}

type linter struct {
	initLenMustBeZero bool
}

func newLinter(initialLengthMustBeZero bool) *linter {
	return &linter{
		initLenMustBeZero: initialLengthMustBeZero,
	}
}

func (l linter) Run(fset *token.FileSet, info *types.Info, nodes ...ast.Node) ([]issue, error) {
	var issues []issue
	for _, node := range nodes {
		var comments []*ast.CommentGroup
		if file, ok := node.(*ast.File); ok {
			comments = file.Comments
		}
		visitor := visitor{
			nonZeroLengthSliceDecls: make(map[uniqDecl]struct{}),
			initLenMustBeZero:       l.initLenMustBeZero,
			info:                    info,
			fset:                    fset,
			comments:                comments,
		}
		ast.Walk(&visitor, node)
		issues = append(issues, visitor.issues...)
	}
	return issues, nil
}

func (v *visitor) Visit(node ast.Node) ast.Visitor {
	switch node := node.(type) {
	case *ast.CallExpr:
		fun, ok := node.Fun.(*ast.Ident)
		if !ok || fun.Name != "append" {
			break
		}
		if sliceIdent, ok := node.Args[0].(*ast.Ident); ok &&
			v.hasNonZeroInitialLength(sliceIdent) &&
			!v.hasNoLintOnSameLine(fun) {
			v.issues = append(v.issues,
				appendIssue{
					name:     sliceIdent.Name,
					pos:      fun.Pos(),
					position: v.fset.Position(fun.Pos()),
				})
		}
	case *ast.AssignStmt:
		for i, right := range node.Rhs {
			if right, ok := right.(*ast.CallExpr); ok {
				fun, ok := right.Fun.(*ast.Ident)
				if !ok || fun.Name != "make" {
					continue
				}
				left := node.Lhs[i]
				if len(right.Args) == 2 {
					if !v.isSlice(right.Args[0]) {
						continue
					} else if lit, ok := right.Args[1].(*ast.BasicLit); ok && lit.Kind == token.INT && lit.Value == "0" {
						continue
					}
					if v.initLenMustBeZero && !v.hasNoLintOnSameLine(fun) {
						v.issues = append(v.issues, mustHaveNonZeroInitLenIssue{
							name:     v.textFor(left),
							pos:      node.Pos(),
							position: v.fset.Position(node.Pos()),
						})
					}
					v.recordNonZeroLengthSlices(left)
				}
			}
		}
	}
	return v
}

func (v *visitor) textFor(node ast.Node) string {
	typeBuf := new(bytes.Buffer)
	if err := printer.Fprint(typeBuf, v.fset, node); err != nil {
		panic(fmt.Sprintf("ERROR: unable to print type: %s", err))
	}
	return typeBuf.String()
}

var warnings io.Writer = os.Stderr

func (v *visitor) hasNonZeroInitialLength(ident *ast.Ident) bool {
	if ident.Obj == nil {
		fmt.Fprintf(warnings, "makezero: could not determine with %q at %s is a slice (missing object type)\n",
			ident.Name, v.fset.Position(ident.Pos()).String())
		return false
	}
	_, exists := v.nonZeroLengthSliceDecls[uniqDecl{
		varName: ident.Obj.Name,
		decl:    ident.Obj.Decl,
	}]
	return exists
}

func (v *visitor) recordNonZeroLengthSlices(node ast.Node) {
	ident, ok := node.(*ast.Ident)
	if !ok {
		return
	}
	if ident.Obj == nil {
		return
	}
	v.nonZeroLengthSliceDecls[uniqDecl{
		varName: ident.Obj.Name,
		decl:    ident.Obj.Decl,
	}] = struct{}{}
}

func (v *visitor) isSlice(node ast.Node) bool {
	if ident, ok := node.(*ast.Ident); ok {
		obj := ident.Obj
		if obj == nil {
			if v.info != nil {
				return v.isSliceType(v.info.ObjectOf(ident).Type())
			}
			return false
		}
		spec, ok := obj.Decl.(*ast.TypeSpec)
		if !ok {
			return false
		}
		node = spec.Type
	}

	if sel, ok := node.(*ast.SelectorExpr); ok {
		if v.info != nil {
			return v.isSliceType(v.info.ObjectOf(sel.Sel).Type())
		}
		return false
	}

	if node, ok := node.(*ast.ArrayType); ok {
		return node.Len == nil
	}
	return false
}

func (v *visitor) isSliceType(t types.Type) bool {
	if t == nil {
		return false
	}
	_, ok := t.Underlying().(*types.Slice)
	return ok
}

func (v *visitor) hasNoLintOnSameLine(node ast.Node) bool {
	nolint := regexp.MustCompile(`^\s*nozero\b`)
	nodePos := v.fset.Position(node.Pos())
	for _, c := range v.comments {
		commentPos := v.fset.Position(c.Pos())
		if commentPos.Line == nodePos.Line && nolint.MatchString(c.Text()) {
			return true
		}
	}
	return false
}
