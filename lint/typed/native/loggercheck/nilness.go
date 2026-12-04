package loggercheck

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/ssa"
)

type nilnessIndex struct {
	pass  *analysis.Pass
	built bool
	calls map[token.Pos]ssa.CallInstruction
}

func (x *nilnessIndex) nonNilVariadicArg(call *ast.CallExpr, argIndex int) (nonNil bool) {
	if x == nil {
		return false
	}
	if !x.built {
		x.built = true
		x.calls = buildCalls(x.pass)
	}
	if x.calls == nil {
		return false
	}

	defer func() {
		if recover() != nil {
			nonNil = false
		}
	}()

	instr := x.calls[call.Lparen]
	if instr == nil {
		return false
	}
	v := variadicValue(instr, argIndex)
	if v == nil {
		return false
	}
	q := query{visiting: make(map[*ssa.Phi]bool)}
	return q.nonNilAt(v, instr.Block(), instr, nil)
}

func buildCalls(pass *analysis.Pass) (calls map[token.Pos]ssa.CallInstruction) {
	defer func() {
		if recover() != nil {
			calls = nil
		}
	}()

	prog := ssa.NewProgram(pass.Fset, 0)
	prog.SetNoReturn(noReturn)
	for _, p := range pass.Pkg.Imports() {
		prog.CreatePackage(p, nil, nil, true)
	}
	pkg := prog.CreatePackage(pass.Pkg, pass.Files, pass.TypesInfo, false)
	pkg.Build()

	var fns []*ssa.Function
	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			if fd, ok := decl.(*ast.FuncDecl); ok {
				if fn := prog.FuncValue(pass.TypesInfo.Defs[fd.Name].(*types.Func)); fn != nil {
					fns = append(fns, fn)
				}
			}
		}
	}
	if initFn := pkg.Func("init"); initFn != nil {
		fns = append(fns, initFn)
	}
	return indexCalls(fns)
}

func indexCalls(fns []*ssa.Function) map[token.Pos]ssa.CallInstruction {
	calls := make(map[token.Pos]ssa.CallInstruction)
	var add func(fn *ssa.Function)
	add = func(fn *ssa.Function) {
		for _, b := range fn.Blocks {
			for _, instr := range b.Instrs {
				ci, ok := instr.(ssa.CallInstruction)
				if !ok {
					continue
				}
				pos := ci.Common().Pos()
				if !pos.IsValid() {
					continue
				}
				if prev, dup := calls[pos]; dup && prev != ci {
					calls[pos] = nil
					continue
				}
				calls[pos] = ci
			}
		}
		for _, anon := range fn.AnonFuncs {
			add(anon)
		}
	}
	for _, fn := range fns {
		add(fn)
	}
	return calls
}

func noReturn(fn *types.Func) bool {
	if fn.Pkg() == nil {
		return false
	}
	path := vendorLessPath(fn.Pkg().Path())
	name := fn.Name()
	isMethod := fn.Signature().Recv() != nil
	switch path {
	case "os":
		return !isMethod && name == "Exit"
	case "runtime":
		return !isMethod && name == "Goexit"
	case "log":
		return strings.HasPrefix(name, "Fatal") || strings.HasPrefix(name, "Panic")
	case "testing":
		switch name {
		case "Fatal", "Fatalf", "FailNow", "Skip", "Skipf", "SkipNow":
			return isMethod
		}
	case "k8s.io/klog/v2":
		return !isMethod &&
			(strings.HasPrefix(name, "Fatal") || strings.HasPrefix(name, "Exit") || name == "FlushAndExit")
	}
	return false
}

func variadicValue(instr ssa.CallInstruction, argIndex int) ssa.Value {
	common := instr.Common()
	arr := common.Args[len(common.Args)-1].(*ssa.Slice).X.(*ssa.Alloc)
	want := int64(argIndex - (common.Signature().Params().Len() - 1))
	for _, ref := range *arr.Referrers() {
		ia, ok := ref.(*ssa.IndexAddr)
		if !ok || ia.Index.(*ssa.Const).Int64() != want {
			continue
		}
		if mi, ok := (*ia.Referrers())[0].(*ssa.Store).Val.(*ssa.MakeInterface); ok {
			return mi.X
		}
		break
	}
	return nil
}

type query struct {
	visiting map[*ssa.Phi]bool
}

func (q *query) nonNilAt(v ssa.Value, b *ssa.BasicBlock, at ssa.Instruction, edgeTo *ssa.BasicBlock) bool {
	switch v := v.(type) {
	case *ssa.Alloc, *ssa.FieldAddr, *ssa.IndexAddr, *ssa.Global,
		*ssa.Function, *ssa.MakeClosure:
		return true
	case *ssa.Const:
		return false
	case *ssa.Phi:
		if q.phi(v) {
			return true
		}
	}

	if conditionFact(v, b, edgeTo) {
		return true
	}
	if dereferencedBefore(v, b, at) {
		return true
	}
	if ct, ok := v.(*ssa.ChangeType); ok {
		return q.nonNilAt(ct.X, b, at, edgeTo)
	}
	return false
}

func (q *query) phi(p *ssa.Phi) bool {
	if q.visiting[p] {
		return true
	}
	q.visiting[p] = true
	defer delete(q.visiting, p)

	preds := p.Block().Preds
	for i, edge := range p.Edges {
		if !q.nonNilAt(edge, preds[i], nil, p.Block()) {
			return false
		}
	}
	return true
}

func conditionFact(v ssa.Value, b, edgeTo *ssa.BasicBlock) bool {
	if edgeTo != nil && branchProvesNonNil(v, b, edgeTo) {
		return true
	}
	for child := b; child != nil; child = child.Idom() {
		if len(child.Preds) != 1 {
			continue
		}
		if branchProvesNonNil(v, child.Preds[0], child) {
			return true
		}
	}
	return false
}

func branchProvesNonNil(v ssa.Value, from, to *ssa.BasicBlock) bool {
	if len(from.Succs) != 2 || from.Succs[0] == from.Succs[1] {
		return false
	}
	binop, ok := from.Instrs[len(from.Instrs)-1].(*ssa.If).Cond.(*ssa.BinOp)
	if !ok || (binop.Op != token.EQL && binop.Op != token.NEQ) {
		return false
	}
	isNilCheck := (binop.X == v && isNilConst(binop.Y)) || (binop.Y == v && isNilConst(binop.X))
	if !isNilCheck {
		return false
	}
	nonNilSucc := from.Succs[1]
	if binop.Op == token.NEQ {
		nonNilSucc = from.Succs[0]
	}
	return to == nonNilSucc
}

func isNilConst(v ssa.Value) bool {
	c, ok := v.(*ssa.Const)
	return ok && c.IsNil()
}

func dereferencedBefore(v ssa.Value, b *ssa.BasicBlock, at ssa.Instruction) bool {
	for _, ref := range *v.Referrers() {
		if !derefs(ref, v) {
			continue
		}
		rb := ref.Block()
		if rb == b {
			for _, in := range b.Instrs {
				if in == at {
					break
				}
				if in == ref {
					return true
				}
			}
			continue
		}
		if rb != nil && rb.Dominates(b) {
			return true
		}
	}
	return false
}

func derefs(instr ssa.Instruction, v ssa.Value) bool {
	switch instr := instr.(type) {
	case *ssa.UnOp:
		return instr.Op == token.MUL && instr.X == v
	case *ssa.FieldAddr:
		return instr.X == v
	case *ssa.Store:
		return instr.Addr == v
	case *ssa.IndexAddr:
		_, isPtr := instr.X.Type().Underlying().(*types.Pointer)
		return isPtr && instr.X == v
	}
	return false
}
