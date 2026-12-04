// Package wastedassign is the wastedassign linter of github.com/sanposhiho/wastedassign/v2 v2.1.0 (MIT), owned by vxc:
// an assignment to a local whose value is never read before the next assignment or return, as upstream reports it.
package wastedassign

import (
	"errors"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/ssa"

	"github.com/versatile-sh/vxc/lint/rule"
)

// Analyzer reports wasted assignments under the name wastedassign.
var Analyzer = rule.Typed{
	Name:     "wastedassign",
	Doc:      "wastedassign finds wasted assignment statements.",
	Run:      run,
	Requires: []*analysis.Analyzer{inspect.Analyzer},
}.Analyzer()

type wastedAssignStruct struct {
	pos    token.Pos
	reason string
}

func run(pass *rule.Pass) error {
	prog := ssa.NewProgram(pass.Fset, ssa.NaiveForm|ssa.BareInits)
	for _, p := range referenced(pass.Analysis()) {
		prog.CreatePackage(p, nil, nil, true)
	}

	info := *pass.TypesInfo
	info.InitOrder = nil
	ssapkg := prog.CreatePackage(pass.Pkg, pass.Files, &info, false)
	ssapkg.Build()

	var srcFuncs []*ssa.Function
	for _, f := range pass.Files {
		for _, decl := range f.Decls {
			if fdecl, ok := decl.(*ast.FuncDecl); ok {
				if fdecl.Name.Name == "_" {
					continue
				}

				fn := pass.TypesInfo.Defs[fdecl.Name].(*types.Func)
				if fn == nil {
					return errors.New("failed to get func's typesinfo")
				}

				f := ssapkg.Prog.FuncValue(fn)
				if f == nil {
					return errors.New("failed to get func's SSA-form intermediate representation")
				}

				var addAnons func(f *ssa.Function)
				addAnons = func(f *ssa.Function) {
					srcFuncs = append(srcFuncs, f)
					for _, anon := range f.AnonFuncs {
						addAnons(anon)
					}
				}
				addAnons(f)
			}
		}
	}

	typeSwitchPos := map[int]bool{}
	inspect := pass.Result(inspect.Analyzer).(*inspector.Inspector)
	inspect.Preorder([]ast.Node{new(ast.TypeSwitchStmt)}, func(n ast.Node) {
		if _, ok := n.(*ast.TypeSwitchStmt); ok {
			typeSwitchPos[pass.Fset.Position(n.Pos()).Line] = true
		}
	})

	var wastedAssignMap []wastedAssignStruct

	for _, sf := range srcFuncs {
		find := newSearch(sf.Blocks)
		for _, bl := range sf.Blocks {
			blCopy := *bl
			for i, ist := range bl.Instrs {
				if _, ok := ist.(*ssa.Store); !ok {
					continue
				}
				blCopy.Instrs = bl.Instrs[i+1:]

				var buf [10]*ssa.Value
				for _, op := range ist.Operands(buf[:0]) {
					if (*op) == nil || !opInLocals(sf.Locals, op) {
						continue
					}

					if ist.Pos() == 0 || typeSwitchPos[pass.Fset.Position(ist.Pos()).Line] {
						continue
					}

					v, ok := (*op).(*ssa.Alloc)
					if !ok {
						continue
					}
					reason := find.reason(&blCopy, *op)
					if reason == notWasted {
						continue
					}

					wastedAssignMap = append(wastedAssignMap, wastedAssignStruct{
						pos:    ist.Pos(),
						reason: reason.String(v),
					})
				}
			}
		}
	}

	for _, was := range wastedAssignMap {
		pass.Report(rule.Diagnostic{Pos: was.pos, Message: was.reason})
	}

	return nil
}

type wastedReason string

const (
	noUseUntilReturn wastedReason = "assigned, but never used afterwards"
	reassignedSoon   wastedReason = "wasted assignment"
	notWasted        wastedReason = ""
)

func (wr wastedReason) String(a *ssa.Alloc) string {
	switch wr {
	case noUseUntilReturn:
		return fmt.Sprintf("assigned to %s, but never used afterwards", a.Comment)
	case reassignedSoon:
		return fmt.Sprintf("assigned to %s, but reassigned without using the value", a.Comment)
	case notWasted:
		return ""
	default:
		return ""
	}
}

type search struct {
	checked []uint8
	op      ssa.Value
}

func newSearch(blocks []*ssa.BasicBlock) *search {
	n := 0
	for _, b := range blocks {
		n = max(n, b.Index+1)
	}
	return &search{checked: make([]uint8, n)}
}

func (s *search) reason(bl *ssa.BasicBlock, op ssa.Value) wastedReason {
	clear(s.checked)
	s.op = op
	return s.next([]*ssa.BasicBlock{bl}, nil)
}

func (s *search) next(bls []*ssa.BasicBlock, skip *ssa.BasicBlock) wastedReason {
	soon := false
	for _, bl := range bls {
		if bl == skip || s.checked[bl.Index] == 2 {
			continue
		}
		s.checked[bl.Index]++
		stored := false
	instrs:
		for _, ist := range bl.Instrs {
			if w, ok := ist.(*ssa.Store); ok {
				for _, v := range [2]ssa.Value{w.Addr, w.Val} {
					if v == s.op {
						if w.Addr.Name() != s.op.Name() {
							return notWasted
						}
						soon, stored = true, true
						break instrs
					}
				}
				continue
			}
			var buf [10]*ssa.Value
			for _, op := range ist.Operands(buf[:0]) {
				if *op == s.op {
					return notWasted
				}
			}
		}
		if len(bl.Succs) != 0 && !stored {
			r := s.next(bl.Succs, bl)
			if r == notWasted {
				return notWasted
			}
			soon = soon || r == reassignedSoon
		}
	}
	if soon {
		return reassignedSoon
	}
	return noUseUntilReturn
}

func opInLocals(locals []*ssa.Alloc, op *ssa.Value) bool {
	for _, l := range locals {
		if *op == ssa.Value(l) {
			return true
		}
	}
	return false
}

func referenced(pass *analysis.Pass) []*types.Package {
	seen := map[*types.Package]bool{pass.Pkg: true}
	var out []*types.Package
	for _, obj := range pass.TypesInfo.Uses {
		switch o := obj.(type) {
		case *types.Func:
			if o.Signature().Recv() != nil {
				continue
			}
		case *types.Var:
			if o.IsField() {
				continue
			}
		default:
			continue
		}
		if p := obj.Pkg(); p != nil && !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	return out
}
