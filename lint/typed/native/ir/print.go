package ir

import (
	"bytes"
	"fmt"
	"go/types"
	"io"
	"reflect"
	"sort"
	"strings"

	"github.com/versatile-sh/vxc/lint/typed/native/ir/internal/typeutil"
)

func relName(v Value, i Node) string {
	if v == nil {
		return "<nil>"
	}
	var from *types.Package
	if i != nil {
		from = i.Parent().relPkg()
	}
	switch v := v.(type) {
	case Member:
		return v.RelString(from)
	case *Const:
		return v.RelString(from)
	}
	return v.Name()
}

func relType(t types.Type, from *types.Package) string {
	return types.TypeString(t, types.RelativeTo(from))
}

func relTerm(term *types.Term, from *types.Package) string {
	s := relType(term.Type(), from)
	if term.Tilde() {
		return "~" + s
	}
	return s
}

func relString(m Member, from *types.Package) string {
	if pkg := m.Package().Pkg; pkg != nil && pkg != from {
		return fmt.Sprintf("%s.%s", pkg.Path(), m.Name())
	}
	return m.Name()
}

// String renders a Parameter as text, as WriteFunction prints it.
func (v *Parameter) String() string {
	from := v.Parent().relPkg()
	return fmt.Sprintf("parameter %s : %s", v.Object().Name(), relType(v.Type(), from))
}

// String renders a FreeVar as text, as WriteFunction prints it.
func (v *FreeVar) String() string {
	from := v.Parent().relPkg()
	return fmt.Sprintf("freevar %s : %s", v.Name(), relType(v.Type(), from))
}

// String renders a Builtin as text, as WriteFunction prints it.
func (v *Builtin) String() string {
	return fmt.Sprintf("builtin %s", v.Name())
}

// String renders an Alloc as text, as WriteFunction prints it.
func (v *Alloc) String() string {
	op := "local"
	if v.Heap {
		op = "new"
	}
	from := v.Parent().relPkg()
	return fmt.Sprintf("%s %s (%s)", op, relType(deref(v.Type()), from), v.Comment())
}

// String renders a Phi as text, as WriteFunction prints it.
func (v *Phi) String() string {
	var b bytes.Buffer
	b.WriteString("phi [")
	for i, edge := range v.Edges {
		if i > 0 {
			b.WriteString(", ")
		}
		if v.block == nil {
			b.WriteString("??")
			continue
		}
		block := -1
		if i < len(v.block.Preds) {
			block = v.block.Preds[i].Index
		}
		fmt.Fprintf(&b, "%d: ", block)
		edgeVal := "<nil>"
		if edge != nil {
			edgeVal = relName(edge, v)
		}
		b.WriteString(edgeVal)
	}
	b.WriteString("]")
	if v.Comment() != "" {
		b.WriteString(" #")
		b.WriteString(v.Comment())
	}
	return b.String()
}

func printCall(v *CallCommon, prefix string, instr Instruction) string {
	var b bytes.Buffer
	b.WriteString(prefix)
	if !v.IsInvoke() {
		b.WriteString(relName(v.Value, instr))
	} else {
		fmt.Fprintf(&b, "invoke %s.%s", relName(v.Value, instr), v.Method.Name())
	}
	b.WriteString("(")
	for i, arg := range v.Args {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(relName(arg, instr))
	}
	if v.Signature().Variadic() {
		b.WriteString("...")
	}
	b.WriteString(")")
	return b.String()
}

// String renders a CallCommon as text, as WriteFunction prints it.
func (c *CallCommon) String() string {
	return printCall(c, "", nil)
}

// String renders a Call as text, as WriteFunction prints it.
func (s *Call) String() string {
	return printCall(&s.Call, "", s)
}

// String renders a BinOp as text, as WriteFunction prints it.
func (v *BinOp) String() string {
	return fmt.Sprintf("%s %s %s", relName(v.X, v), v.Op.String(), relName(v.Y, v))
}

// String renders an UnOp as text, as WriteFunction prints it.
func (v *UnOp) String() string {
	return fmt.Sprintf("%s%s", v.Op, relName(v.X, v))
}

// String renders a Load as text, as WriteFunction prints it.
func (v *Load) String() string {
	return fmt.Sprintf("*%s", relName(v.X, v))
}

func printConv(prefix string, v, x Value) string {
	from := v.Parent().relPkg()
	return fmt.Sprintf("%s %s <- %s (%s)",
		prefix,
		relType(v.Type(), from),
		relType(x.Type(), from),
		relName(x, v.(Instruction)))
}

// String renders a ChangeType as text, as WriteFunction prints it.
func (v *ChangeType) String() string { return printConv("changetype", v, v.X) }

// String renders a Convert as text, as WriteFunction prints it.
func (v *Convert) String() string { return printConv("convert", v, v.X) }

// String renders a ChangeInterface as text, as WriteFunction prints it.
func (v *ChangeInterface) String() string { return printConv("change interface", v, v.X) }

// String renders a SliceToArrayPointer as text, as WriteFunction prints it.
func (v *SliceToArrayPointer) String() string { return printConv("slice to array pointer", v, v.X) }

// String renders a SliceToArray as text, as WriteFunction prints it.
func (v *SliceToArray) String() string { return printConv("SliceToArray", v, v.X) }

// String renders a MakeInterface as text, as WriteFunction prints it.
func (v *MakeInterface) String() string { return printConv("make", v, v.X) }

// String renders a MultiConvert as text, as WriteFunction prints it.
func (v *MultiConvert) String() string {
	from := v.Parent().relPkg()

	var b strings.Builder
	b.WriteString(printConv("multiconvert", v, v.X))
	b.WriteString(" [")
	for i, s := range termListOf(v.from) {
		for j, d := range termListOf(v.to) {
			if i != 0 || j != 0 {
				b.WriteString(" | ")
			}
			fmt.Fprintf(&b, "%s <- %s", relTerm(d, from), relTerm(s, from))
		}
	}
	b.WriteString("]")
	return b.String()
}

// String renders a MakeClosure as text, as WriteFunction prints it.
func (v *MakeClosure) String() string {
	var b bytes.Buffer
	fmt.Fprintf(&b, "make closure %s", relName(v.Fn, v))
	if v.Bindings != nil {
		b.WriteString(" [")
		for i, c := range v.Bindings {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(relName(c, v))
		}
		b.WriteString("]")
	}
	return b.String()
}

// String renders a MakeSlice as text, as WriteFunction prints it.
func (v *MakeSlice) String() string {
	from := v.Parent().relPkg()
	return fmt.Sprintf("make %s %s %s",
		relType(v.Type(), from),
		relName(v.Len, v),
		relName(v.Cap, v))
}

// String renders a Slice as text, as WriteFunction prints it.
func (v *Slice) String() string {
	var b bytes.Buffer
	b.WriteString("slice ")
	b.WriteString(relName(v.X, v))
	b.WriteString("[")
	if v.Low != nil {
		b.WriteString(relName(v.Low, v))
	}
	b.WriteString(":")
	if v.High != nil {
		b.WriteString(relName(v.High, v))
	}
	if v.Max != nil {
		b.WriteString(":")
		b.WriteString(relName(v.Max, v))
	}
	b.WriteString("]")
	return b.String()
}

// String renders a MakeMap as text, as WriteFunction prints it.
func (v *MakeMap) String() string {
	res := ""
	if v.Reserve != nil {
		res = relName(v.Reserve, v)
	}
	from := v.Parent().relPkg()
	return fmt.Sprintf("make %s %s", relType(v.Type(), from), res)
}

// String renders a MakeChan as text, as WriteFunction prints it.
func (v *MakeChan) String() string {
	from := v.Parent().relPkg()
	return fmt.Sprintf("make %s %s", relType(v.Type(), from), relName(v.Size, v))
}

// String renders a FieldAddr as text, as WriteFunction prints it.
func (v *FieldAddr) String() string {
	name := "?"
	if fld := fieldOf(deref(v.X.Type()), v.Field); fld != nil {
		name = fld.Name()
	}
	return fmt.Sprintf("&%s.%s [#%d]", relName(v.X, v), name, v.Field)
}

// String renders a Field as text, as WriteFunction prints it.
func (v *Field) String() string {
	name := "?"
	if fld := fieldOf(v.X.Type(), v.Field); fld != nil {
		name = fld.Name()
	}
	return fmt.Sprintf("%s.%s [#%d]", relName(v.X, v), name, v.Field)
}

// String renders an IndexAddr as text, as WriteFunction prints it.
func (v *IndexAddr) String() string {
	return fmt.Sprintf("&%s[%s]", relName(v.X, v), relName(v.Index, v))
}

// String renders an Index as text, as WriteFunction prints it.
func (v *Index) String() string {
	return fmt.Sprintf("%s[%s]", relName(v.X, v), relName(v.Index, v))
}

// String renders a MapLookup as text, as WriteFunction prints it.
func (v *MapLookup) String() string {
	return fmt.Sprintf("%s[%s]%s", relName(v.X, v), relName(v.Index, v), commaOk(v.CommaOk))
}

// String renders a StringLookup as text, as WriteFunction prints it.
func (v *StringLookup) String() string {
	return fmt.Sprintf("%s[%s]", relName(v.X, v), relName(v.Index, v))
}

// String renders a Range as text, as WriteFunction prints it.
func (v *Range) String() string {
	return "range " + relName(v.X, v)
}

// String renders a Next as text, as WriteFunction prints it.
func (v *Next) String() string {
	return "next " + relName(v.Iter, v)
}

// String renders a TypeAssert as text, as WriteFunction prints it.
func (v *TypeAssert) String() string {
	from := v.Parent().relPkg()
	return fmt.Sprintf("typeassert%s %s.(%s)", commaOk(v.CommaOk), relName(v.X, v), relType(v.AssertedType, from))
}

// String renders an Extract as text, as WriteFunction prints it.
func (v *Extract) String() string {
	name := v.Tuple.Type().(*types.Tuple).At(v.Index).Name()
	if name == "" {
		return fmt.Sprintf("extract %s #%d", relName(v.Tuple, v), v.Index)
	} else {
		return fmt.Sprintf("extract %s #%d (%s)", relName(v.Tuple, v), v.Index, name)
	}
}

// String renders a Jump as text, as WriteFunction prints it.
func (s *Jump) String() string {
	block := -1
	if s.block != nil && len(s.block.Succs) == 1 {
		block = s.block.Succs[0].Index
	}
	str := fmt.Sprintf("jump %d", block)
	if s.Comment() != "" {
		str = fmt.Sprintf("%s # %s", str, s.Comment())
	}
	return str
}

// String renders an Unreachable as text, as WriteFunction prints it.
func (s *Unreachable) String() string {
	return "Unreachable"
}

// String renders an If as text, as WriteFunction prints it.
func (s *If) String() string {
	tblock, fblock := -1, -1
	if s.block != nil && len(s.block.Succs) == 2 {
		tblock = s.block.Succs[0].Index
		fblock = s.block.Succs[1].Index
	}
	return fmt.Sprintf("if %s goto %d else %d", relName(s.Cond, s), tblock, fblock)
}

// String renders a ConstantSwitch as text, as WriteFunction prints it.
func (s *ConstantSwitch) String() string {
	var b bytes.Buffer
	fmt.Fprintf(&b, "ConstantSwitch %s", relName(s.Tag, s))
	for _, cond := range s.Conds {
		fmt.Fprintf(&b, " %s", relName(cond, s))
	}
	fmt.Fprint(&b, " →")
	for _, succ := range s.block.Succs {
		fmt.Fprintf(&b, " b%d", succ.Index)
	}
	return b.String()
}

// String renders a CompositeValue as text, as WriteFunction prints it.
func (v *CompositeValue) String() string {
	var b bytes.Buffer
	fmt.Fprint(&b, "{")
	first := true

	var printValue func(idx int, vv Value)
	switch typ := typeutil.CoreType(v.typ).(type) {
	case *types.Struct:
		printValue = func(idx int, vv Value) {
			fieldName := typ.Field(idx).Name()
			fmt.Fprintf(&b, "%s: %s", fieldName, relName(vv, v))
		}
	case *types.Array:
		if v.NumSet >= len(v.Values) {
			printValue = func(idx int, vv Value) {
				fmt.Fprint(&b, relName(vv, v))
			}
		} else {
			printValue = func(idx int, vv Value) {
				fmt.Fprintf(&b, "%d: %s", idx, relName(vv, v))
			}
		}
	default:
		panic(fmt.Sprintf("internal error: unexpected type %T (%v)", typ, typ))
	}
	for i, vv := range v.Values {
		if !first {
			fmt.Fprint(&b, ", ")
		}
		first = false
		printValue(i, vv)
	}
	fmt.Fprint(&b, "}")
	return b.String()
}

// String renders a TypeSwitch as text, as WriteFunction prints it.
func (s *TypeSwitch) String() string {
	var b bytes.Buffer
	fmt.Fprintf(&b, "switch %s.(type)", relName(s.Tag, s))
	for _, cond := range s.Conds {
		fmt.Fprintf(&b, " %s", relType(cond, s.block.parent.relPkg()))
	}
	return b.String()
}

// String renders a Go as text, as WriteFunction prints it.
func (s *Go) String() string {
	return printCall(&s.Call, "go ", s)
}

// String renders a Panic as text, as WriteFunction prints it.
func (s *Panic) String() string {
	return "panic " + relName(s.X, s)
}

// String renders a Return as text, as WriteFunction prints it.
func (s *Return) String() string {
	var b bytes.Buffer
	b.WriteString("return")
	for i, r := range s.Results {
		if i == 0 {
			b.WriteString(" ")
		} else {
			b.WriteString(", ")
		}
		b.WriteString(relName(r, s))
	}
	return b.String()
}

// String renders a RunDefers as text, as WriteFunction prints it.
func (*RunDefers) String() string {
	return "rundefers"
}

// String renders a Send as text, as WriteFunction prints it.
func (s *Send) String() string {
	return fmt.Sprintf("send %s <- %s", relName(s.Chan, s), relName(s.X, s))
}

// String renders a Recv as text, as WriteFunction prints it.
func (recv *Recv) String() string {
	return fmt.Sprintf("<-%s", relName(recv.Chan, recv))
}

// String renders a Defer as text, as WriteFunction prints it.
func (s *Defer) String() string {
	prefix := "defer "
	if s.DeferStack != nil {
		prefix += "[" + relName(s.DeferStack, s) + "] "
	}
	c := printCall(&s.Call, prefix, s)
	return c
}

// String renders a Select as text, as WriteFunction prints it.
func (s *Select) String() string {
	var b bytes.Buffer
	for i, st := range s.States {
		if i > 0 {
			b.WriteString(", ")
		}
		if st.Dir == types.RecvOnly {
			b.WriteString("<-")
			b.WriteString(relName(st.Chan, s))
		} else {
			b.WriteString(relName(st.Chan, s))
			b.WriteString("<-")
			b.WriteString(relName(st.Send, s))
		}
	}
	non := ""
	if !s.Blocking {
		non = "non"
	}
	return fmt.Sprintf("select %sblocking [%s]", non, b.String())
}

// String renders a Store as text, as WriteFunction prints it.
func (s *Store) String() string {
	return fmt.Sprintf("*%s = %s", relName(s.Addr, s), relName(s.Val, s))
}

// String renders a BlankStore as text, as WriteFunction prints it.
func (s *BlankStore) String() string {
	return fmt.Sprintf("_ = %s", relName(s.Val, s))
}

// String renders a MapUpdate as text, as WriteFunction prints it.
func (s *MapUpdate) String() string {
	return fmt.Sprintf("%s[%s] = %s", relName(s.Map, s), relName(s.Key, s), relName(s.Value, s))
}

func (s *debugRef) String() string {
	p := s.Parent().Prog.Fset.Position(s.Pos())
	var descr any
	if s.object != nil {
		descr = s.object
	} else {
		descr = reflect.TypeOf(s.Expr)
	}
	var addr string
	if s.IsAddr {
		addr = "address of "
	}
	return fmt.Sprintf("; %s%s @ %d:%d is %s", addr, descr, p.Line, p.Column, s.X.Name())
}

// String renders a Package as text, as WriteFunction prints it.
func (p *Package) String() string {
	return "package " + p.Pkg.Path()
}

var _ io.WriterTo = (*Package)(nil)

// WriteTo writes the disassembly of a Package to w.
func (p *Package) WriteTo(w io.Writer) (int64, error) {
	var buf bytes.Buffer
	WritePackage(&buf, p)
	n, err := w.Write(buf.Bytes())
	return int64(n), err
}

// WritePackage writes to buf a human-readable summary of p.
func WritePackage(buf *bytes.Buffer, p *Package) {
	fmt.Fprintf(buf, "%s:\n", p)

	var names []string
	maxname := 0
	for name := range p.Members {
		if l := len(name); l > maxname {
			maxname = l
		}
		names = append(names, name)
	}

	from := p.Pkg
	sort.Strings(names)
	for _, name := range names {
		switch mem := p.Members[name].(type) {
		case *NamedConst:
			fmt.Fprintf(buf, "  const %-*s %s = %s\n",
				maxname, name, mem.Name(), mem.Value.RelString(from))

		case *Function:
			fmt.Fprintf(buf, "  func  %-*s %s\n",
				maxname, name, relType(mem.Type(), from))

		case *Type:
			fmt.Fprintf(buf, "  type  %-*s %s\n",
				maxname, name, relType(mem.Type().Underlying(), from))
			for _, meth := range typeutil.IntuitiveMethodSet(mem.Type(), &p.Prog.MethodSets) {
				fmt.Fprintf(buf, "    %s\n", types.SelectionString(meth, types.RelativeTo(from)))
			}

		case *Global:
			fmt.Fprintf(buf, "  var   %-*s %s\n",
				maxname, name, relType(deref(mem.Type()), from))
		}
	}

	fmt.Fprintf(buf, "\n")
}

func commaOk(x bool) string {
	if x {
		return ",ok"
	}
	return ""
}
