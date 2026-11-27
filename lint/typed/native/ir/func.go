package ir

import (
	"bytes"
	"cmp"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"io"
	"iter"
	"os"
	"reflect"
	"slices"
	"strings"
)

func (f *Function) objectOf(id *ast.Ident) types.Object {
	if o := f.info.ObjectOf(id); o != nil {
		return o
	}
	panic(fmt.Sprintf("no types.Object for ast.Ident %s @ %s",
		id.Name, f.Prog.Fset.Position(id.Pos())))
}

func (f *Function) instrs() iter.Seq[Instruction] {
	return func(yield func(i Instruction) bool) {
		for _, block := range f.Blocks {
			for _, instr := range block.Instrs {
				if !yield(instr) {
					return
				}
			}
		}
	}
}

func (f *Function) typeOf(e ast.Expr) types.Type {
	if T := f.info.TypeOf(e); T != nil {
		return f.typ(T)
	}
	panic(fmt.Sprintf("no type for %T @ %s", e, f.Prog.Fset.Position(e.Pos())))
}

func (f *Function) typ(T types.Type) types.Type {
	return f.subst.typ(T)
}

func (f *Function) instanceType(id *ast.Ident) types.Type {
	if t, ok := f.info.Instances[id]; ok {
		return t.Type
	}
	return f.typeOf(id)
}

func (f *Function) selection(selector *ast.SelectorExpr) *selection {
	sel := f.info.Selections[selector]
	if sel == nil {
		return nil
	}

	switch sel.Kind() {
	case types.MethodExpr, types.MethodVal:
		if recv := f.typ(sel.Recv()); recv != sel.Recv() {
			pkg := f.declaredPackage().Pkg
			obj, index, indirect := types.LookupFieldOrMethod(recv, true, pkg, sel.Obj().Name())

			sig := obj.Type().(*types.Signature)
			sig = changeRecv(sig, newVar(sig.Recv().Name(), recv))
			if sel.Kind() == types.MethodExpr {
				sig = recvAsFirstArg(sig)
			}
			return &selection{
				kind:     sel.Kind(),
				recv:     recv,
				typ:      sig,
				obj:      obj,
				index:    index,
				indirect: indirect,
			}
		}
	}
	return toSelection(sel)
}

type targets struct {
	tail         *targets
	_break       *BasicBlock
	_continue    *BasicBlock
	_fallthrough *BasicBlock
}

type lblock struct {
	label     *types.Label
	resolved  bool
	_goto     *BasicBlock
	_break    *BasicBlock
	_continue *BasicBlock
}

func (f *Function) label(label *ast.Ident) *types.Label {
	return f.objectOf(label).(*types.Label)
}

func (f *Function) lblockOf(label *types.Label) *lblock {
	lb := f.lblocks[label]
	if lb == nil {
		lb = &lblock{
			label: label,
			_goto: f.newBasicBlock(label.Name()),
		}
		if f.lblocks == nil {
			f.lblocks = make(map[*types.Label]*lblock)
		}
		f.lblocks[label] = lb
	}
	return lb
}

func labelledBlock(f *Function, label *types.Label, tok token.Token) *BasicBlock {
	if lb := f.lblocks[label]; lb != nil {
		var block *BasicBlock
		switch tok {
		case token.BREAK:
			block = lb._break
		case token.CONTINUE:
			block = lb._continue
		case token.GOTO:
			block = lb._goto
		}
		if block != nil {
			return block
		}
	}
	if f.jump != nil {
		return labelledBlock(f.parent, label, tok)
	}
	return nil
}

func targetedBlock(f *Function, tok token.Token) *BasicBlock {
	if f == nil {
		return nil
	}
	for t := f.targets; t != nil; t = t.tail {
		var block *BasicBlock
		switch tok {
		case token.BREAK:
			block = t._break
		case token.CONTINUE:
			block = t._continue
		case token.FALLTHROUGH:
			block = t._fallthrough
		}
		if block != nil {
			return block
		}
	}
	return targetedBlock(f.parent, tok)
}

func (f *Function) addResultVar(v *types.Var, source ast.Node) {
	name := v.Name()
	if name == "" {
		name = fmt.Sprintf("res.%d", len(f.results))
	}
	result := emitLocalVar(f, v, source)
	result.comment = name
	f.results = append(f.results, result)
	f.returnVars = append(f.returnVars, v)
}

func (f *Function) addParamVar(v *types.Var, source ast.Node) *Parameter {
	name := v.Name()
	if name == "" {
		name = fmt.Sprintf("arg%d", len(f.Params))
	}
	param := &Parameter{name: name, typ: f.typ(v.Type()), parent: f}
	param.setSource(source)
	param.object = v
	f.Params = append(f.Params, param)
	return param
}

func (f *Function) addSpilledParam(obj *types.Var, source ast.Node) {
	param := f.addParamVar(obj, source)
	spill := emitLocalVar(f, obj, source)
	emitStore(f, spill, param, source)
}

func (f *Function) startBody() {
	entry := f.newBasicBlock("entry")
	f.currentBlock = entry
	f.vars = make(map[*types.Var]Value)
}

func (f *Function) blockset(i int) *BlockSet {
	bs := &f.blocksets[i]
	if len(bs.values) != len(f.Blocks) {
		if cap(bs.values) >= len(f.Blocks) {
			bs.values = bs.values[:len(f.Blocks)]
			bs.Clear()
		} else {
			bs.values = make([]bool, len(f.Blocks))
		}
	} else {
		bs.Clear()
	}
	return bs
}

func (f *Function) createSyntacticParams(recv *ast.FieldList, functype *ast.FuncType) {
	if recv != nil {
		for _, field := range recv.List {
			for _, n := range field.Names {
				f.addSpilledParam(identVar(f, n), n)
			}
			if field.Names == nil {
				f.addParamVar(f.Signature.Recv(), field)
			}
		}
	}

	if functype.Params != nil {
		n := len(f.Params)
		for _, field := range functype.Params.List {
			for _, n := range field.Names {
				f.addSpilledParam(identVar(f, n), n)
			}
			if field.Names == nil {
				f.addParamVar(f.Signature.Params().At(len(f.Params)-n), field)
			}
		}
	}

	if functype.Results != nil {
		for _, field := range functype.Results.List {
			for _, n := range field.Names {
				v := identVar(f, n)
				f.addResultVar(v, n)
			}
			if field.Names == nil {
				v := f.Signature.Results().At(len(f.results))
				f.addResultVar(v, field.Type)
			}
		}
	}
}

func (f *Function) createDeferStack() {
	f.deferstack = newVar("defer$stack", tDeferStack)
	call := &Call{Call: CallCommon{Value: vDeferStack}}
	call.setType(tDeferStack)
	deferstack := f.emit(call, nil)
	spill := emitLocalVar(f, f.deferstack, nil)
	emitStore(f, spill, deferstack, nil)
}

func numberNodes(f *Function) {
	var base ID
	for _, b := range f.Blocks {
		for _, instr := range b.Instrs {
			if instr == nil {
				continue
			}
			base++
			instr.setID(base)
		}
	}
}

func updateOperandsReferrers(instr Instruction, ops []*Value) {
	for _, op := range ops {
		if r := *op; r != nil {
			if refs := (*op).Referrers(); refs != nil {
				if len(*refs) == 0 {
					*refs = make([]Instruction, 1, 2)
					(*refs)[0] = instr
				} else {
					*refs = append(*refs, instr)
				}
			}
		}
	}
}

func buildReferrers(f *Function) {
	var rands []*Value

	for _, b := range f.Blocks {
		for _, instr := range b.Instrs {
			rands = instr.Operands(rands[:0])
			updateOperandsReferrers(instr, rands)
		}
	}
}

func (f *Function) finishBody() {
	f.currentBlock = nil
	f.lblocks = nil
	f.returnVars = nil
	f.jump = nil
	f.source = nil
	f.exits = nil

	j := 0
	for _, l := range f.Locals {
		if !l.Heap {
			f.Locals[j] = l
			j++
		}
	}
	for i := j; i < len(f.Locals); i++ {
		f.Locals[i] = nil
	}
	f.Locals = f.Locals[:j]

	optimizeBlocks(f)
	buildReferrers(f)
	buildDomTree(f)
	buildSCCs(f)

	if f.Prog.mode&NaiveForm == 0 {
		for lift(f) {
		}
		if doSimplifyConstantCompositeValues {
			for simplifyConstantCompositeValues(f) {
			}
		}
	}

	if f.debugInfo() {
		n := 0
		for _, b := range f.Blocks {
			for _, instr := range b.Instrs {
				if _, ok := instr.(*debugRef); ok {
					n++
				}
			}
		}
		refs := make([]exprValue, 0, n)
		for _, b := range f.Blocks {
			newInstrs := b.Instrs[:0]
			for _, instr := range b.Instrs {
				if instr, ok := instr.(*debugRef); ok {
					if refs := instr.X.Referrers(); refs != nil && !instr.gone {
						*refs = slices.DeleteFunc(*refs, func(ref Instruction) bool {
							d, ok := ref.(*debugRef)
							if ok {
								d.gone = true
							}
							return ok
						})
					}
					refs = append(refs, exprValue{exprKey(instr.Expr), instr.Expr, instr.X, instr.IsAddr})
					continue
				}
				newInstrs = append(newInstrs, instr)
			}
			clear(b.Instrs[len(newInstrs):])
			b.Instrs = newInstrs
		}
		slices.SortStableFunc(refs, func(a, b exprValue) int { return cmp.Compare(a.key, b.key) })
		f.exprToValue = refs
	}

	f.results = nil
	f.deferstack = nil
	f.vars = nil

	numberNodes(f)

	f.subst = nil

	if !f.isGenericOrigin() {
		f.info = nil
	}

	numberNodes(f)
}

func (f *Function) done() {
	assert(f.parent == nil, "done called on an anonymous function")

	var visit func(*Function)
	visit = func(f *Function) {
		for _, anon := range f.AnonFuncs {
			visit(anon)
		}

		f.uniq = 0
		f.build = nil

		if f.Prog.mode&PrintFunctions != 0 {
			printMu.Lock()
			_, _ = f.WriteTo(os.Stdout)
			printMu.Unlock()
		}

		if f.Prog.mode&SanityCheckFunctions != 0 {
			mustSanityCheck(f, nil)
		}
	}
	visit(f)
}

func isUselessPhi(phi *Phi) (Value, bool) {
	var v0 Value
	if len(phi.Edges) == 0 {
		panic("φ with no edges")
	}
	for _, e := range phi.Edges {
		if e == nil {
			panic(fmt.Sprintf("φ has nil edge: %v", phi))
		}
		if e == phi {
			continue
		}
		if v0 == nil {
			v0 = e
		}
		if v0 != e {
			if v0, ok := v0.(*Const); ok {
				if e, ok := e.(*Const); ok {
					if v0.typ == e.typ && v0.Value == e.Value {
						continue
					}
				}
			}
			return nil, false
		}
	}
	if v0 == nil {
		panic("trying to replace φ with nil")
	}
	return v0, true
}

func (f *Function) removeNilBlocks() {
	j := 0
	for _, b := range f.Blocks {
		if b != nil {
			b.Index = j
			f.Blocks[j] = b
			j++
		}
	}
	for i := j; i < len(f.Blocks); i++ {
		f.Blocks[i] = nil
	}
	f.Blocks = f.Blocks[:j]
}

// SetDebugMode sets the debug mode for package pkg. If true, all its functions will include full debug info.
func (p *Package) SetDebugMode(debug bool) {
	p.debug = debug
}

func (f *Function) debugInfo() bool {
	p := f.declaredPackage()
	return p != nil && p.debug
}

func (f *Function) lookup(obj *types.Var, escaping bool) Value {
	if v, ok := f.vars[obj]; ok {
		if escaping {
			switch v := v.(type) {
			case *Alloc:
				v.Heap = true
			case *Phi:
				for _, edge := range v.Edges {
					if alloc, ok := edge.(*Alloc); ok {
						alloc.Heap = true
					}
				}
			}
		}
		return v
	}

	if f.parent == nil {
		panic("no ir.Value for " + obj.String())
	}
	outer := f.parent.lookup(obj, true)
	v := &FreeVar{
		name:   obj.Name(),
		typ:    outer.Type(),
		outer:  outer,
		parent: f,
	}
	f.vars[obj] = v
	f.FreeVars = append(f.FreeVars, v)
	return v
}

func (f *Function) emit(instr Instruction, source ast.Node) Value {
	return f.currentBlock.emit(instr, source)
}

// RelString renders a Function with package names relative to from.
func (f *Function) RelString(from *types.Package) string {
	if f.parent != nil {
		parent := f.parent.RelString(from)
		for i, anon := range f.parent.AnonFuncs {
			if anon == f {
				return fmt.Sprintf("%s$%d", parent, 1+i)
			}
		}

		return f.name
	}

	if recv := f.Signature.Recv(); recv != nil {
		return f.relMethod(from, recv.Type())
	}

	if f.method != nil {
		return f.relMethod(from, f.method.recv)
	}

	if len(f.FreeVars) == 1 && strings.HasSuffix(f.name, "$bound") {
		return f.relMethod(from, f.FreeVars[0].Type())
	}

	if p := f.relPkg(); p != nil && p != from {
		return fmt.Sprintf("%s.%s", p.Path(), f.name)
	}

	return f.name
}

func (f *Function) relMethod(from *types.Package, recv types.Type) string {
	return fmt.Sprintf("(%s).%s", relType(recv, from), f.name)
}

func writeSignature(buf *bytes.Buffer, from *types.Package, name string, sig *types.Signature) {
	buf.WriteString("func ")
	if recv := sig.Recv(); recv != nil {
		buf.WriteString("(")
		if name := recv.Name(); name != "" {
			buf.WriteString(name)
			buf.WriteString(" ")
		}
		types.WriteType(buf, recv.Type(), types.RelativeTo(from))
		buf.WriteString(") ")
	}
	buf.WriteString(name)
	types.WriteSignature(buf, sig, types.RelativeTo(from))
}

func (f *Function) declaredPackage() *Package {
	switch {
	case f.Pkg != nil:
		return f.Pkg
	case f.topLevelOrigin != nil:
		return f.topLevelOrigin.Pkg
	case f.parent != nil:
		return f.parent.declaredPackage()
	default:
		return nil
	}
}

func (f *Function) relPkg() *types.Package {
	if p := f.declaredPackage(); p != nil {
		return p.Pkg
	}
	return nil
}

var _ io.WriterTo = (*Function)(nil)

// WriteTo writes the disassembly of a Function to w.
func (f *Function) WriteTo(w io.Writer) (int64, error) {
	var buf bytes.Buffer
	WriteFunction(&buf, f)
	n, err := w.Write(buf.Bytes())
	return int64(n), err
}

// WriteFunction writes to buf a human-readable "disassembly" of f.
func WriteFunction(buf *bytes.Buffer, f *Function) {
	fmt.Fprintf(buf, "# Name: %s\n", f.String())
	if f.Pkg != nil {
		fmt.Fprintf(buf, "# Package: %s\n", f.Pkg.Pkg.Path())
	}
	if syn := f.Synthetic; syn != "" {
		fmt.Fprintln(buf, "# Synthetic:", syn)
	}
	if pos := f.Pos(); pos.IsValid() {
		fmt.Fprintf(buf, "# Location: %s\n", f.Prog.Fset.Position(pos))
	}

	if f.parent != nil {
		fmt.Fprintf(buf, "# Parent: %s\n", f.parent.Name())
	}

	from := f.relPkg()

	const punchcard = 80
	const padding = "        "

	if f.FreeVars != nil {
		buf.WriteString("# Free variables:\n")
		for i, fv := range f.FreeVars {
			fmt.Fprintf(buf, "# % 3d:%s%s %s\n", i, padding, fv.Name(), relType(fv.Type(), from))
		}
	}

	if len(f.Locals) > 0 {
		buf.WriteString("# Locals:\n")
		for i, l := range f.Locals {
			fmt.Fprintf(buf, "# % 3d:%s%s %s\n", i, padding, l.Name(), relType(deref(l.Type()), from))
		}
	}
	writeSignature(buf, from, f.Name(), f.Signature)
	buf.WriteString(":\n")

	if f.Blocks == nil {
		buf.WriteString(padding)
		buf.WriteString("(external)\n")
	}

	for _, b := range f.Blocks {
		if b == nil {
			fmt.Fprintf(buf, ".nil:\n")
			continue
		}
		n, _ := fmt.Fprintf(buf, "%d:", b.Index)
		bmsg := fmt.Sprintf("%s P:%d S:%d", b.Comment, len(b.Preds), len(b.Succs))
		if b.Idom() != nil {
			bmsg = fmt.Sprintf("%s idom:%d", bmsg, b.Idom().Index)
		}
		fmt.Fprintf(buf, "%*s%s\n", punchcard-1-n-len(bmsg), "", bmsg)

		if false {
			fmt.Fprintf(buf, "%s# CFG: %s --> %s --> %s\n", padding, b.Preds, b, b.Succs)
		}
		for _, instr := range b.Instrs {
			buf.WriteString(padding)
			switch v := instr.(type) {
			case Value:
				l := punchcard - len(padding)
				if name := v.Name(); name != "" {
					n, _ := fmt.Fprintf(buf, "%s = ", name)
					l -= n
				}
				n, _ := buf.WriteString(instr.String())
				l -= n
				if t := v.Type(); t != nil {
					buf.WriteByte(' ')
					ts := relType(t, from)
					l -= len(ts) + len("  ")
					if l > 0 {
						fmt.Fprintf(buf, "%*s", l, "")
					}
					buf.WriteString(ts)
				}
			case nil:
				buf.WriteString("<deleted>")
			default:
				buf.WriteString(instr.String())
			}
			if f.Prog.mode&LogSource != 0 {
				if pos := instr.Pos(); pos.IsValid() {
					fmt.Fprintf(buf, " L%d", f.Prog.Fset.Position(pos).Line)
				}
			}
			buf.WriteString("\n")
		}
	}
	buf.WriteString("\n")
}

func (f *Function) newBasicBlock(comment string) *BasicBlock {
	b := &BasicBlock{
		Index:   len(f.Blocks),
		Comment: comment,
		parent:  f,
	}
	b.Succs = b.succs2[:0]
	f.Blocks = append(f.Blocks, b)
	return b
}

// NewFunction returns a new synthetic Function instance belonging to prog, with its name and signature fields set as
// specified.
func (prog *Program) NewFunction(name string, sig *types.Signature, provenance string) *Function {
	return &Function{Prog: prog, name: name, Signature: sig, Synthetic: provenance}
}

func killInstruction(instr Instruction) {
	ops := instr.Operands(nil)
	for _, op := range ops {
		if refs := (*op).Referrers(); refs != nil {
			*refs = removeInstr(*refs, instr)
		}
	}
}

// Syntax returns the function's syntax (*ast.Func{Decl,Lit}) if it was produced from syntax or an *ast.RangeStmt if it
// is a range-over-func yield function.
func (f *Function) Syntax() ast.Node { return f.syntax }

func identVar(fn *Function, id *ast.Ident) *types.Var {
	return fn.info.Defs[id].(*types.Var)
}

func unique(f *Function) int64 {
	f.uniq++
	return f.uniq
}

type exit struct {
	id     int64
	from   *Function
	to     *Function
	source ast.Node

	block *BasicBlock
	label *types.Label
}

func storeVar(f *Function, x *types.Var, v Value, source ast.Node) {
	emitStore(f, f.lookup(x, true), v, source)
}

func labelExit(fn *Function, label *types.Label, source ast.Node) *exit {
	e := &exit{
		id:     unique(fn),
		from:   fn,
		to:     nil,
		source: source,
		label:  label,
	}
	fn.exits = append(fn.exits, e)
	return e
}

func blockExit(fn *Function, block *BasicBlock, source ast.Node) *exit {
	e := &exit{
		id:     unique(fn),
		from:   fn,
		to:     block.parent,
		source: source,
		block:  block,
	}
	fn.exits = append(fn.exits, e)
	return e
}

func returnExit(fn *Function, source ast.Node) *exit {
	e := &exit{
		id:     unique(fn),
		from:   fn,
		to:     fn.source,
		source: source,
	}
	fn.exits = append(fn.exits, e)
	return e
}

func (f *Function) isGenericOrigin() bool {
	return (f.typeparams.Len() > 0 && len(f.typeargs) == 0) ||
		(f.recvtypeparams.Len() > 0 && len(f.recvtypeargs) == 0)
}

type exprValue struct {
	key    uintptr
	expr   ast.Expr
	v      Value
	isAddr bool
}

func exprKey(e ast.Expr) uintptr { return reflect.ValueOf(e).Pointer() }

func (f *Function) lookupExpr(e ast.Expr) (exprValue, bool) {
	if e == nil {
		return exprValue{}, false
	}
	refs := f.exprToValue
	key := exprKey(e)
	i, _ := slices.BinarySearchFunc(refs, key, func(r exprValue, k uintptr) int { return cmp.Compare(r.key, k) })
	for ; i < len(refs) && refs[i].key == key; i++ {
		if refs[i].expr == e {
			return refs[i], true
		}
	}
	return exprValue{}, false
}
