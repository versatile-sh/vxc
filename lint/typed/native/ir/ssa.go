package ir

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"iter"
	"math/big"
	"reflect"
	"slices"
	"strings"
	"sync"
	"unsafe"

	"github.com/versatile-sh/vxc/lint/typed/native/ir/internal/typeparams"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/internal/typeutil"
)

const (
	doSimplifyConstantCompositeValues = false
)

// ID numbers a value of a function.
type ID int

// A Program is a partial or complete Go program converted to IR form.
type Program struct {
	Fset       *token.FileSet
	imported   map[string]*Package
	packages   map[*types.Package]*Package
	mode       BuilderMode
	MethodSets typeutil.MethodSetCache

	canon *canonizer
	ctxt  *types.Context

	methodsMu  sync.Mutex
	methodSets typeutil.Map[*methodSet]

	hasParamsMu sync.Mutex
	hasParams   typeparams.Free

	makeInterfaceTypesMu sync.Mutex
	makeInterfaceTypes   map[types.Type]unit

	objectMethodsMu sync.Mutex
	objectMethods   map[*types.Func]*Function

	noReturn func(*types.Func) bool
	skipBody func(*types.Func) bool
}

// A Package is a single analyzed Go package containing Members for all package-level functions, variables, constants
// and types it declares.
type Package struct {
	Prog      *Program
	Pkg       *types.Package
	Members   map[string]Member
	Functions []*Function
	values    map[types.Object]Member
	init      *Function
	debug     bool
	syntax    bool
	lazy      bool
	lazyMu    sync.Mutex

	buildOnce   sync.Once
	ninit       int32
	info        *types.Info
	files       []*ast.File
	created     []*Function
	initVersion map[ast.Expr]string
}

// A Member is a member of a Go package, implemented by *NamedConst, *Global, *Function, or *Type; they are created by
// package-level const, var, func and type declarations respectively.
type Member interface {
	Name() string
	String() string
	RelString(*types.Package) string
	Object() types.Object
	Type() types.Type
	Token() token.Token
	Package() *Package
}

// A Type is a Member of a Package representing a package-level named type.
type Type struct {
	object *types.TypeName
	pkg    *Package
}

// A NamedConst is a Member of a Package representing a package-level named constant.
type NamedConst struct {
	object *types.Const
	Value  *Const
	pkg    *Package
}

// A Value is an IR value that can be referenced by an instruction.
type Value interface {
	Name() string

	String() string

	Type() types.Type

	Parent() *Function

	Referrers() *[]Instruction

	Operands(rands []*Value) []*Value

	Source() ast.Node

	Pos() token.Pos
}

// An Instruction is an IR instruction that computes a new Value or has some effect.
type Instruction interface {
	setSource(ast.Node)
	setID(ID)

	Comment() string

	String() string

	ID() ID

	Parent() *Function

	Block() *BasicBlock

	setBlock(*BasicBlock)

	Operands(rands []*Value) []*Value

	Referrers() *[]Instruction

	Source() ast.Node

	Pos() token.Pos
}

// A Node is a node in the IR value graph. Every concrete type that implements Node is also either a Value, an
// Instruction, or both.
type Node interface {
	String() string
	Source() ast.Node
	Pos() token.Pos
	Parent() *Function

	Operands(rands []*Value) []*Value
	Referrers() *[]Instruction
}

// Function represents the parameters, results, and code of a function or method.
type Function struct {
	name      string
	object    *types.Func
	method    *selection
	Signature *types.Signature
	pos       token.Pos
	syntax    ast.Node

	Synthetic string
	info      *types.Info
	goversion string

	parent *Function
	Pkg    *Package
	Prog   *Program

	exprToValue []exprValue

	buildshared *task

	Params    []*Parameter
	FreeVars  []*FreeVar
	Locals    []*Alloc
	Blocks    []*BasicBlock
	Recover   *BasicBlock
	AnonFuncs []*Function
	referrers []Instruction
	anonIdx   int32

	SCCs []*SCC

	recvtypeparams *types.TypeParamList
	recvtypeargs   []types.Type
	typeparams     *types.TypeParamList
	typeargs       []types.Type
	topLevelOrigin *Function
	generic        *generic

	build            buildFunc
	currentBlock     *BasicBlock
	vars             map[*types.Var]Value
	results          []*Alloc
	returnVars       []*types.Var
	targets          *targets
	lblocks          map[*types.Label]*lblock
	subst            *subster
	jump             *types.Var
	deferstack       *types.Var
	source           *Function
	exits            []*exit
	uniq             int64
	liftableBlockMap BlockMap[liftableBlockDesc]

	blocksets [4]BlockSet
}

// BasicBlock represents an IR basic block.
type BasicBlock struct {
	Index        int
	Comment      string
	parent       *Function
	Instrs       []Instruction
	Preds, Succs []*BasicBlock
	SCC          *SCC
	succs2       [2]*BasicBlock
	dom          domInfo
	gaps         int
	rundefers    int
}

// SCC is a strongly connected component of a function's blocks.
type SCC struct {
	Index        int
	Blocks       []*BasicBlock
	Preds, Succs []*SCC
	reachable    big.Int
}

// A FreeVar represents a free variable of the function to which it belongs.
type FreeVar struct {
	node

	name      string
	typ       types.Type
	parent    *Function
	referrers []Instruction

	outer Value
}

// A Parameter represents an input parameter of a function.
type Parameter struct {
	node

	name      string
	object    *types.Var
	typ       types.Type
	parent    *Function
	referrers []Instruction
}

// A Const represents a value known at build time.
type Const struct {
	node

	typ   types.Type
	Value constant.Value
}

// AggregateConst is a constant of an array or struct type, by its element values.
type AggregateConst struct {
	node

	typ    types.Type
	Values []Value
}

// CompositeValue is an array or struct value of a composite literal; Bitmap records which elements were given.
type CompositeValue struct {
	register

	Bitmap big.Int
	NumSet int
	Values []Value
}

// Constant is a Const or an AggregateConst.
type Constant interface {
	Value
	aConstant()
	RelString(*types.Package) string
}

func (*Const) aConstant()          {}
func (*AggregateConst) aConstant() {}

// A Global is a named Value holding the address of a package-level variable.
type Global struct {
	node

	name   string
	object types.Object
	typ    types.Type

	Pkg *Package
}

// A Builtin represents a specific use of a built-in function, e.g. len.
type Builtin struct {
	node

	name string
	sig  *types.Signature
}

// The Alloc instruction reserves space for a variable of the given type, zero-initializes it, and yields its address.
type Alloc struct {
	register
	Heap  bool
	index int
}

// The Phi instruction represents an SSA φ-node, which combines values that differ across incoming control-flow edges
// and yields a new value. Within a block, all φ-nodes must appear before all non-φ nodes.
type Phi struct {
	register
	Edges []Value

	live bool
}

// The Call instruction represents a function or method call.
type Call struct {
	register
	Call CallCommon
}

// The BinOp instruction yields the result of binary operation X Op Y.
type BinOp struct {
	register
	Op   token.Token
	X, Y Value
}

// The UnOp instruction yields the result of Op X. XOR is bitwise complement. SUB is negation. NOT is logical negation.
type UnOp struct {
	register
	Op token.Token
	X  Value
}

// The Load instruction loads a value from a memory address.
type Load struct {
	register
	X Value
}

// The ChangeType instruction applies to X a value-preserving type change to Type().
type ChangeType struct {
	register
	X Value
}

// The Convert instruction yields the conversion of value X to type Type(). One or both of those types is basic (but
// possibly named).
type Convert struct {
	register
	X Value
}

// The MultiConvert instruction yields the conversion of value X to type Type(). Either X.Type() or Type() must be a
// type parameter. Each type in the type set of X.Type() can be converted to each type in the type set of Type().
type MultiConvert struct {
	register
	X        Value
	from, to types.Type
}

// ChangeInterface constructs a value of one interface type from a value of another interface type known to be
// assignable to it. This operation cannot fail.
type ChangeInterface struct {
	register
	X Value
}

// The SliceToArrayPointer instruction yields the conversion of slice X to array pointer.
type SliceToArrayPointer struct {
	register
	X Value
}

// The SliceToArray instruction yields the conversion of slice X to array.
type SliceToArray struct {
	register
	X Value
}

// MakeInterface constructs an instance of an interface type from a value of a concrete type.
type MakeInterface struct {
	register
	X Value
}

// The MakeClosure instruction yields a closure value whose code is Fn and whose free variables' values are supplied by
// Bindings.
type MakeClosure struct {
	register
	Fn       Value
	Bindings []Value
}

// The MakeMap instruction creates a new hash-table-based map object and yields a value of kind map.
type MakeMap struct {
	register
	Reserve Value
}

// The MakeChan instruction creates a new channel object and yields a value of kind chan.
type MakeChan struct {
	register
	Size Value
}

// The MakeSlice instruction yields a slice of length Len backed by a newly allocated array of length Cap.
type MakeSlice struct {
	register
	Len Value
	Cap Value
}

// The Slice instruction yields a slice of an existing string, slice or *array X between optional integer bounds Low and
// High.
type Slice struct {
	register
	X              Value
	Low, High, Max Value
}

// The FieldAddr instruction yields the address of Field of *struct X.
type FieldAddr struct {
	register
	X     Value
	Field int
}

// The Field instruction yields the Field of struct X.
type Field struct {
	register
	X     Value
	Field int
}

// The IndexAddr instruction yields the address of the element at index Index of collection X. Index is an integer
// expression.
type IndexAddr struct {
	register
	X     Value
	Index Value
}

// The Index instruction yields element Index of collection X, an array, string or type parameter containing an array, a
// string, a pointer to an, array or a slice.
type Index struct {
	register
	X     Value
	Index Value
}

// The MapLookup instruction yields element Index of collection X, a map. Index is the appropriate key type.
type MapLookup struct {
	register
	X       Value
	Index   Value
	CommaOk bool
}

// The StringLookup instruction yields element Index of collection X, a string. Index is an integer expression.
type StringLookup struct {
	register
	X     Value
	Index Value
}

// SelectState is a helper for Select. It represents one goal state and its corresponding communication.
type SelectState struct {
	Dir       types.ChanDir
	Chan      Value
	Send      Value
	Pos       token.Pos
	DebugNode ast.Node
}

// The Select instruction tests whether (or blocks until) one of the specified sent or received states is entered.
type Select struct {
	register
	States   []*SelectState
	Blocking bool
}

// The Range instruction yields an iterator over the domain and range of X, which must be a string or map.
type Range struct {
	register
	X Value
}

// The Next instruction reads and advances the (map or string) iterator Iter and returns a 3-tuple value (ok, k, v). If
// the iterator is not exhausted, ok is true and k and v are the next elements of the domain and range, respectively.
type Next struct {
	register
	Iter     Value
	IsString bool
}

// The TypeAssert instruction tests whether interface value X has type AssertedType.
type TypeAssert struct {
	register
	X            Value
	AssertedType types.Type
	CommaOk      bool
}

// The Extract instruction yields component Index of Tuple.
type Extract struct {
	register
	Tuple Value
	Index int
}

// The Jump instruction transfers control to the sole successor of its owning block.
type Jump struct {
	anInstruction
}

// The Unreachable pseudo-instruction signals that execution cannot continue after the preceding function call because
// it terminates the process.
type Unreachable struct {
	anInstruction
}

// The If instruction transfers control to one of the two successors of its owning block, depending on the boolean Cond:
// the first if true, the second if false.
type If struct {
	anInstruction
	Cond Value
}

// ConstantSwitch transfers control to the successor of the first of Conds that equals Tag; a nil cond is the default
// branch.
type ConstantSwitch struct {
	anInstruction
	Tag   Value
	Conds []Value
}

// TypeSwitch yields the index of the first of Conds that the dynamic type of Tag matches.
type TypeSwitch struct {
	register
	Tag   Value
	Conds []types.Type
}

// The Return instruction returns values and control back to the calling function.
type Return struct {
	anInstruction
	Results []Value
}

// The RunDefers instruction pops and invokes the entire stack of procedure calls pushed by Defer instructions in this
// function.
type RunDefers struct {
	anInstruction
}

// The Panic instruction initiates a panic with value X.
type Panic struct {
	anInstruction
	X Value
}

// The Go instruction creates a new goroutine and calls the specified function within it.
type Go struct {
	anInstruction
	Call CallCommon
}

// The Defer instruction pushes the specified call onto a stack of functions to be called by a RunDefers instruction or
// by a panic.
type Defer struct {
	anInstruction
	Call       CallCommon
	DeferStack Value
}

// The Send instruction sends X on channel Chan.
type Send struct {
	anInstruction
	Chan, X Value
}

// The Recv instruction receives from channel Chan.
type Recv struct {
	register
	Chan    Value
	CommaOk bool
}

// The Store instruction stores Val at address Addr. Stores can be of arbitrary types.
type Store struct {
	anInstruction
	Addr Value
	Val  Value
}

// The BlankStore instruction is emitted for assignments to the blank identifier.
type BlankStore struct {
	anInstruction
	Val Value
}

// The MapUpdate instruction updates the association of Map[Key] to Value.
type MapUpdate struct {
	anInstruction
	Map   Value
	Key   Value
	Value Value
}

type debugRef struct {
	anInstruction
	Expr   ast.Expr
	object types.Object
	IsAddr bool
	gone   bool
	X      Value
}

type register struct {
	anInstruction
	typ       types.Type
	referrers []Instruction
}

type node struct {
	source ast.Node
}

func (n *node) setSource(source ast.Node) { n.source = source }
func (n *node) Source() ast.Node          { return n.source }

func (n *node) Pos() token.Pos {
	if n.source != nil {
		return n.source.Pos()
	}
	return token.NoPos
}

type anInstruction struct {
	node
	id      ID
	block   *BasicBlock
	comment string
}

func (v *anInstruction) setID(id ID) {
	v.id = id
}

func (v anInstruction) ID() ID {
	return v.id
}

func (v anInstruction) Comment() string {
	return v.comment
}

// CallCommon is contained by Go, Defer and Call to hold the common parts of a function or method call.
type CallCommon struct {
	Value  Value
	Method *types.Func
	Args   []Value

	source ast.Node
}

// IsInvoke returns true if this call has "invoke" (not "call") mode.
func (c *CallCommon) IsInvoke() bool {
	return c.Method != nil
}

// Pos returns the source position of a CallCommon.
func (c *CallCommon) Pos() token.Pos {
	if c.source != nil {
		return c.source.Pos()
	}
	return token.NoPos
}

// Signature returns the signature of the called function.
func (c *CallCommon) Signature() *types.Signature {
	if c.Method != nil {
		return c.Method.Type().(*types.Signature)
	}
	return typeutil.CoreType(c.Value.Type()).(*types.Signature)
}

// StaticCallee returns the callee if this is a trivially static "call"-mode call to a function.
func (c *CallCommon) StaticCallee() *Function {
	switch fn := c.Value.(type) {
	case *Function:
		return fn
	case *MakeClosure:
		return fn.Fn.(*Function)
	}
	return nil
}

// Description returns a description of the mode of this call suitable for a user interface, e.g., "static method call".
func (c *CallCommon) Description() string {
	switch fn := c.Value.(type) {
	case *Builtin:
		return "built-in function call"
	case *MakeClosure:
		return "static function closure call"
	case *Function:
		if fn.Signature.Recv() != nil {
			return "static method call"
		}
		return "static function call"
	}
	if c.IsInvoke() {
		return "dynamic method call"
	}
	return "dynamic function call"
}

// The CallInstruction interface, implemented by *Go, *Defer and *Call, exposes the common parts of function-calling
// instructions, yet provides a way back to the Value defined by *Call alone.
type CallInstruction interface {
	Instruction
	Common() *CallCommon
	Value() *Call
}

// Common returns the call of a Call.
func (s *Call) Common() *CallCommon { return &s.Call }

// Common returns the call of a Defer.
func (s *Defer) Common() *CallCommon { return &s.Call }

// Common returns the call of a Go.
func (s *Go) Common() *CallCommon { return &s.Call }

func (s *Call) setSource(source ast.Node)  { s.source = source; s.Call.source = source }
func (s *Defer) setSource(source ast.Node) { s.source = source; s.Call.source = source }
func (s *Go) setSource(source ast.Node)    { s.source = source; s.Call.source = source }

// Value returns the call when the instruction is a Call, and nil for Go and Defer.
func (s *Call) Value() *Call { return s }

// Value returns the call when the instruction is a Call, and nil for Go and Defer.
func (s *Defer) Value() *Call { return nil }

// Value returns the call when the instruction is a Call, and nil for Go and Defer.
func (s *Go) Value() *Call { return nil }

// Type returns the type of a Builtin.
func (v *Builtin) Type() types.Type { return v.sig }

// Name returns the name of a Builtin.
func (v *Builtin) Name() string { return v.name }

// Referrers returns the instructions that refer to a Builtin, or nil when it does not track them.
func (*Builtin) Referrers() *[]Instruction { return nil }

// Pos returns the source position of a Builtin.
func (v *Builtin) Pos() token.Pos { return token.NoPos }

// Object returns the types object of a Builtin, or nil.
func (v *Builtin) Object() types.Object { return types.Universe.Lookup(v.name) }

// Parent returns the function that holds a Builtin, or nil.
func (v *Builtin) Parent() *Function { return nil }

// Type returns the type of a FreeVar.
func (v *FreeVar) Type() types.Type { return v.typ }

// Name returns the name of a FreeVar.
func (v *FreeVar) Name() string { return v.name }

// Referrers returns the instructions that refer to a FreeVar, or nil when it does not track them.
func (v *FreeVar) Referrers() *[]Instruction { return &v.referrers }

// Parent returns the function that holds a FreeVar, or nil.
func (v *FreeVar) Parent() *Function { return v.parent }

// Type returns the type of a Global.
func (v *Global) Type() types.Type { return v.typ }

// Name returns the name of a Global.
func (v *Global) Name() string { return v.name }

// Parent returns the function that holds a Global, or nil.
func (v *Global) Parent() *Function { return nil }

// Referrers returns the instructions that refer to a Global, or nil when it does not track them.
func (v *Global) Referrers() *[]Instruction { return nil }

// Token returns the token of the declaration kind of a Global.
func (v *Global) Token() token.Token { return token.VAR }

// Object returns the types object of a Global, or nil.
func (v *Global) Object() types.Object { return v.object }

// String renders a Global as text, as WriteFunction prints it.
func (v *Global) String() string { return v.RelString(nil) }

// Package returns the package of a Global.
func (v *Global) Package() *Package { return v.Pkg }

// RelString renders a Global with package names relative to from.
func (v *Global) RelString(from *types.Package) string { return relString(v, from) }

// Name returns the name of a Function.
func (f *Function) Name() string { return f.name }

// Type returns the type of a Function.
func (f *Function) Type() types.Type { return f.Signature }

// Token returns the token of the declaration kind of a Function.
func (f *Function) Token() token.Token { return token.FUNC }

// Object returns the types object of a Function, or nil.
func (f *Function) Object() types.Object {
	if f.object != nil {
		return types.Object(f.object)
	}
	return nil
}

// String renders a Function as text, as WriteFunction prints it.
func (f *Function) String() string { return f.RelString(nil) }

// Package returns the package of a Function.
func (f *Function) Package() *Package { return f.Pkg }

// Parent returns the function that holds a Function, or nil.
func (f *Function) Parent() *Function { return f.parent }

// Referrers returns the instructions that refer to a Function, or nil when it does not track them.
func (f *Function) Referrers() *[]Instruction {
	if f.parent != nil {
		return &f.referrers
	}
	return nil
}

// Returns returns an iterator over all blocks containing return statements.
func (f *Function) Returns() iter.Seq[*BasicBlock] {
	return func(yield func(*BasicBlock) bool) {
		for _, b := range f.Blocks {
			if _, ok := b.Control().(*Return); ok {
				if !yield(b) {
					return
				}
			}
		}
	}
}

// Exits returns an iterator over all blocks that have no successors.
func (f *Function) Exits() iter.Seq[*BasicBlock] {
	return func(yield func(*BasicBlock) bool) {
		for _, b := range f.Blocks {
			if len(b.Succs) == 0 {
				if !yield(b) {
					return
				}
			}
		}
	}
}

// Nodes returns an iterator over the basic block indices.
func (f *Function) Nodes() iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := range f.Blocks {
			if !yield(i) {
				return
			}
		}
	}
}

// NumNodes returns the number of basic blocks in the graph.
func (f *Function) NumNodes() int { return len(f.Blocks) }

// IsCompact marks the graph as compactly numbered: its nodes are the block indices [0, NumNodes()).
func (f *Function) IsCompact() {}

// Out returns an iterator over the successor block indices of a given node.
func (f *Function) Out(node int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for _, succ := range f.Blocks[node].Succs {
			if !yield(succ.Index) {
				return
			}
		}
	}
}

// Type returns the type of a Parameter.
func (v *Parameter) Type() types.Type { return v.typ }

// Name returns the name of a Parameter.
func (v *Parameter) Name() string { return v.name }

// Object returns the types object of a Parameter, or nil.
func (v *Parameter) Object() types.Object { return v.object }

// Referrers returns the instructions that refer to a Parameter, or nil when it does not track them.
func (v *Parameter) Referrers() *[]Instruction { return &v.referrers }

// Pos returns the source position of a Parameter.
func (v *Parameter) Pos() token.Pos { return v.object.Pos() }

// Parent returns the function that holds a Parameter, or nil.
func (v *Parameter) Parent() *Function { return v.parent }

// TypeParams are the function's type parameters if generic or the type parameters that were instantiated if fn is an
// instantiation.
func (f *Function) TypeParams() *types.TypeParamList {
	return consTypeParamLists(f.recvtypeparams, f.typeparams)
}

func consTypeParamLists(l, r *types.TypeParamList) *types.TypeParamList {
	if l.Len() == 0 {
		return r
	}
	if r.Len() == 0 {
		return l
	}

	tpars := make([]*types.TypeParam, l.Len()+r.Len())
	for i := range l.Len() {
		tpars[i] = l.At(i)
	}
	for i := range r.Len() {
		tpars[i+l.Len()] = r.At(i)
	}
	t := reflect.TypeFor[types.TypeParamList]()
	if t.NumField() != 1 {
		panic("TypeParamList has unexpected fields")
	}
	if f := t.Field(0); f.Offset != 0 || f.Type != reflect.TypeFor[[]*types.TypeParam]() {
		panic("TypeParamList field is not []*TypeParam")
	}
	return (*types.TypeParamList)(unsafe.Pointer(&tpars))
}

// TypeArgs are the types that TypeParams() were instantiated by to create fn from fn.Origin().
func (f *Function) TypeArgs() []types.Type {
	return slices.Concat(f.recvtypeargs, f.typeargs)
}

// Origin returns the generic function from which fn was instantiated, or nil if fn is not an instantiation.
func (f *Function) Origin() *Function {
	if f.parent != nil && f.parent.hasTypeArgs() {
		f.declaredPackage().Build()
	}
	return origin(f)
}

func (f *Function) hasTypeParams() bool {
	return f.recvtypeparams.Len()+f.typeparams.Len() > 0
}

func (f *Function) hasTypeArgs() bool {
	return len(f.recvtypeargs)+len(f.typeargs) > 0
}

func (f *Function) subrtargs(m *types.Func) []types.Type {
	return f.subst.types(receiverTypeArgs(m))
}

func (f *Function) subtargs(id *ast.Ident) []types.Type {
	return f.subst.types(instanceArgs(f.info, id))
}

func targstr(targs []types.Type) string {
	var sb strings.Builder
	if len(targs) > 0 {
		sb.WriteString("[")
		for i := range targs {
			if i > 0 {
				sb.WriteString(", ")
			}
			sb.WriteString(targs[i].String())
		}
		sb.WriteString("]")
	}
	return sb.String()
}

func origin(fn *Function) *Function {
	if fn.parent != nil && fn.parent.hasTypeArgs() {
		return origin(fn.parent).AnonFuncs[fn.anonIdx]
	}
	return fn.topLevelOrigin
}

// Type returns the type of an Alloc.
func (v *Alloc) Type() types.Type { return v.typ }

// Referrers returns the instructions that refer to an Alloc, or nil when it does not track them.
func (v *Alloc) Referrers() *[]Instruction { return &v.referrers }

func (v *register) Type() types.Type          { return v.typ }
func (v *register) setType(typ types.Type)    { v.typ = typ }
func (v *register) Name() string              { return fmt.Sprintf("t%d", v.id) }
func (v *register) Referrers() *[]Instruction { return &v.referrers }

func (v *anInstruction) Parent() *Function          { return v.block.parent }
func (v *anInstruction) Block() *BasicBlock         { return v.block }
func (v *anInstruction) setBlock(block *BasicBlock) { v.block = block }
func (v *anInstruction) Referrers() *[]Instruction  { return nil }

// Name returns the name of a Type.
func (t *Type) Name() string { return t.object.Name() }

// Pos returns the source position of a Type.
func (t *Type) Pos() token.Pos { return t.object.Pos() }

// Type returns the type of a Type.
func (t *Type) Type() types.Type { return t.object.Type() }

// Token returns the token of the declaration kind of a Type.
func (t *Type) Token() token.Token { return token.TYPE }

// Object returns the types object of a Type, or nil.
func (t *Type) Object() types.Object { return t.object }

// String renders a Type as text, as WriteFunction prints it.
func (t *Type) String() string { return t.RelString(nil) }

// Package returns the package of a Type.
func (t *Type) Package() *Package { return t.pkg }

// RelString renders a Type with package names relative to from.
func (t *Type) RelString(from *types.Package) string { return relString(t, from) }

// Name returns the name of a NamedConst.
func (c *NamedConst) Name() string { return c.object.Name() }

// Pos returns the source position of a NamedConst.
func (c *NamedConst) Pos() token.Pos { return c.object.Pos() }

// String renders a NamedConst as text, as WriteFunction prints it.
func (c *NamedConst) String() string { return c.RelString(nil) }

// Type returns the type of a NamedConst.
func (c *NamedConst) Type() types.Type { return c.object.Type() }

// Token returns the token of the declaration kind of a NamedConst.
func (c *NamedConst) Token() token.Token { return token.CONST }

// Object returns the types object of a NamedConst, or nil.
func (c *NamedConst) Object() types.Object { return c.object }

// Package returns the package of a NamedConst.
func (c *NamedConst) Package() *Package { return c.pkg }

// RelString renders a NamedConst with package names relative to from.
func (c *NamedConst) RelString(from *types.Package) string { return relString(c, from) }

// Pos returns the source position of a Function.
func (f *Function) Pos() token.Pos { return f.pos }

// Source returns the syntax the function was built from, or nil.
func (f *Function) Source() ast.Node { return f.syntax }

func (s *debugRef) Object() types.Object { return s.object }

// Func returns the package-level function of the specified name, or nil if not found.
func (p *Package) Func(name string) (f *Function) {
	f, _ = p.Members[name].(*Function)
	return
}

// Var returns the package-level variable of the specified name, or nil if not found.
func (p *Package) Var(name string) (g *Global) {
	g, _ = p.Members[name].(*Global)
	return
}

// Const returns the package-level constant of the specified name, or nil if not found.
func (p *Package) Const(name string) (c *NamedConst) {
	c, _ = p.Members[name].(*NamedConst)
	return
}

// Type returns the type of a Package.
func (p *Package) Type(name string) (t *Type) {
	t, _ = p.Members[name].(*Type)
	return
}

func (s *debugRef) Pos() token.Pos { return s.Expr.Pos() }

// Operands appends the addresses of the operands of an Alloc to rands and returns it.
func (v *Alloc) Operands(rands []*Value) []*Value {
	return rands
}

// Operands appends the addresses of the operands of a BinOp to rands and returns it.
func (v *BinOp) Operands(rands []*Value) []*Value {
	return append(rands, &v.X, &v.Y)
}

// Operands appends the addresses of the operands of a CallCommon to rands and returns it.
func (c *CallCommon) Operands(rands []*Value) []*Value {
	rands = append(rands, &c.Value)
	for i := range c.Args {
		rands = append(rands, &c.Args[i])
	}
	return rands
}

// Operands appends the addresses of the operands of a Go to rands and returns it.
func (s *Go) Operands(rands []*Value) []*Value {
	return s.Call.Operands(rands)
}

// Operands appends the addresses of the operands of a Call to rands and returns it.
func (s *Call) Operands(rands []*Value) []*Value {
	return s.Call.Operands(rands)
}

// Operands appends the addresses of the operands of a Defer to rands and returns it.
func (s *Defer) Operands(rands []*Value) []*Value {
	return append(s.Call.Operands(rands), &s.DeferStack)
}

// Operands appends the addresses of the operands of a ChangeInterface to rands and returns it.
func (v *ChangeInterface) Operands(rands []*Value) []*Value {
	return append(rands, &v.X)
}

// Operands appends the addresses of the operands of a ChangeType to rands and returns it.
func (v *ChangeType) Operands(rands []*Value) []*Value {
	return append(rands, &v.X)
}

// Operands appends the addresses of the operands of a Convert to rands and returns it.
func (v *Convert) Operands(rands []*Value) []*Value {
	return append(rands, &v.X)
}

// Operands appends the addresses of the operands of a MultiConvert to rands and returns it.
func (v *MultiConvert) Operands(rands []*Value) []*Value {
	return append(rands, &v.X)
}

// Operands appends the addresses of the operands of a SliceToArrayPointer to rands and returns it.
func (v *SliceToArrayPointer) Operands(rands []*Value) []*Value {
	return append(rands, &v.X)
}

// Operands appends the addresses of the operands of a SliceToArray to rands and returns it.
func (v *SliceToArray) Operands(rands []*Value) []*Value {
	return append(rands, &v.X)
}

func (s *debugRef) Operands(rands []*Value) []*Value {
	return append(rands, &s.X)
}

// Operands appends the addresses of the operands of an Extract to rands and returns it.
func (v *Extract) Operands(rands []*Value) []*Value {
	return append(rands, &v.Tuple)
}

// Operands appends the addresses of the operands of a Field to rands and returns it.
func (v *Field) Operands(rands []*Value) []*Value {
	return append(rands, &v.X)
}

// Operands appends the addresses of the operands of a FieldAddr to rands and returns it.
func (v *FieldAddr) Operands(rands []*Value) []*Value {
	return append(rands, &v.X)
}

// Operands appends the addresses of the operands of an If to rands and returns it.
func (s *If) Operands(rands []*Value) []*Value {
	return append(rands, &s.Cond)
}

// Operands appends the addresses of the operands of a ConstantSwitch to rands and returns it.
func (s *ConstantSwitch) Operands(rands []*Value) []*Value {
	rands = append(rands, &s.Tag)
	for i := range s.Conds {
		rands = append(rands, &s.Conds[i])
	}
	return rands
}

// Operands appends the addresses of the operands of a TypeSwitch to rands and returns it.
func (s *TypeSwitch) Operands(rands []*Value) []*Value {
	rands = append(rands, &s.Tag)
	return rands
}

// Operands appends the addresses of the operands of an Index to rands and returns it.
func (v *Index) Operands(rands []*Value) []*Value {
	return append(rands, &v.X, &v.Index)
}

// Operands appends the addresses of the operands of an IndexAddr to rands and returns it.
func (v *IndexAddr) Operands(rands []*Value) []*Value {
	return append(rands, &v.X, &v.Index)
}

// Operands appends the addresses of the operands of a Jump to rands and returns it.
func (*Jump) Operands(rands []*Value) []*Value {
	return rands
}

// Operands appends the addresses of the operands of an Unreachable to rands and returns it.
func (*Unreachable) Operands(rands []*Value) []*Value {
	return rands
}

// Operands appends the addresses of the operands of a MapLookup to rands and returns it.
func (v *MapLookup) Operands(rands []*Value) []*Value {
	return append(rands, &v.X, &v.Index)
}

// Operands appends the addresses of the operands of a StringLookup to rands and returns it.
func (v *StringLookup) Operands(rands []*Value) []*Value {
	return append(rands, &v.X, &v.Index)
}

// Operands appends the addresses of the operands of a MakeChan to rands and returns it.
func (v *MakeChan) Operands(rands []*Value) []*Value {
	return append(rands, &v.Size)
}

// Operands appends the addresses of the operands of a MakeClosure to rands and returns it.
func (v *MakeClosure) Operands(rands []*Value) []*Value {
	rands = append(rands, &v.Fn)
	for i := range v.Bindings {
		rands = append(rands, &v.Bindings[i])
	}
	return rands
}

// Operands appends the addresses of the operands of a MakeInterface to rands and returns it.
func (v *MakeInterface) Operands(rands []*Value) []*Value {
	return append(rands, &v.X)
}

// Operands appends the addresses of the operands of a MakeMap to rands and returns it.
func (v *MakeMap) Operands(rands []*Value) []*Value {
	return append(rands, &v.Reserve)
}

// Operands appends the addresses of the operands of a MakeSlice to rands and returns it.
func (v *MakeSlice) Operands(rands []*Value) []*Value {
	return append(rands, &v.Len, &v.Cap)
}

// Operands appends the addresses of the operands of a MapUpdate to rands and returns it.
func (s *MapUpdate) Operands(rands []*Value) []*Value {
	return append(rands, &s.Map, &s.Key, &s.Value)
}

// Operands appends the addresses of the operands of a Next to rands and returns it.
func (v *Next) Operands(rands []*Value) []*Value {
	return append(rands, &v.Iter)
}

// Operands appends the addresses of the operands of a Panic to rands and returns it.
func (s *Panic) Operands(rands []*Value) []*Value {
	return append(rands, &s.X)
}

// Operands appends the addresses of the operands of a Phi to rands and returns it.
func (v *Phi) Operands(rands []*Value) []*Value {
	for i := range v.Edges {
		rands = append(rands, &v.Edges[i])
	}
	return rands
}

// Operands appends the addresses of the operands of a Range to rands and returns it.
func (v *Range) Operands(rands []*Value) []*Value {
	return append(rands, &v.X)
}

// Operands appends the addresses of the operands of a Return to rands and returns it.
func (s *Return) Operands(rands []*Value) []*Value {
	for i := range s.Results {
		rands = append(rands, &s.Results[i])
	}
	return rands
}

// Operands appends the addresses of the operands of a RunDefers to rands and returns it.
func (*RunDefers) Operands(rands []*Value) []*Value {
	return rands
}

// Operands appends the addresses of the operands of a Select to rands and returns it.
func (s *Select) Operands(rands []*Value) []*Value {
	for i := range s.States {
		rands = append(rands, &s.States[i].Chan, &s.States[i].Send)
	}
	return rands
}

// Operands appends the addresses of the operands of a Send to rands and returns it.
func (s *Send) Operands(rands []*Value) []*Value {
	return append(rands, &s.Chan, &s.X)
}

// Operands appends the addresses of the operands of a Recv to rands and returns it.
func (recv *Recv) Operands(rands []*Value) []*Value {
	return append(rands, &recv.Chan)
}

// Operands appends the addresses of the operands of a Slice to rands and returns it.
func (v *Slice) Operands(rands []*Value) []*Value {
	return append(rands, &v.X, &v.Low, &v.High, &v.Max)
}

// Operands appends the addresses of the operands of a Store to rands and returns it.
func (s *Store) Operands(rands []*Value) []*Value {
	return append(rands, &s.Addr, &s.Val)
}

// Operands appends the addresses of the operands of a BlankStore to rands and returns it.
func (s *BlankStore) Operands(rands []*Value) []*Value {
	return append(rands, &s.Val)
}

// Operands appends the addresses of the operands of a TypeAssert to rands and returns it.
func (v *TypeAssert) Operands(rands []*Value) []*Value {
	return append(rands, &v.X)
}

// Operands appends the addresses of the operands of an UnOp to rands and returns it.
func (v *UnOp) Operands(rands []*Value) []*Value {
	return append(rands, &v.X)
}

// Operands appends the addresses of the operands of a Load to rands and returns it.
func (v *Load) Operands(rands []*Value) []*Value {
	return append(rands, &v.X)
}

// Operands appends the addresses of the operands of an AggregateConst to rands and returns it.
func (v *AggregateConst) Operands(rands []*Value) []*Value {
	for i := range v.Values {
		rands = append(rands, &v.Values[i])
	}
	return rands
}

// Operands appends the addresses of the operands of a CompositeValue to rands and returns it.
func (v *CompositeValue) Operands(rands []*Value) []*Value {
	for i := range v.Values {
		rands = append(rands, &v.Values[i])
	}
	return rands
}

// Operands appends the addresses of the operands of a Builtin to rands and returns it.
func (v *Builtin) Operands(rands []*Value) []*Value { return rands }

// Operands appends the addresses of the operands of a FreeVar to rands and returns it.
func (v *FreeVar) Operands(rands []*Value) []*Value { return rands }

// Operands appends the addresses of the operands of a Const to rands and returns it.
func (c *Const) Operands(rands []*Value) []*Value { return rands }

// Operands appends the addresses of the operands of a Function to rands and returns it.
func (f *Function) Operands(rands []*Value) []*Value { return rands }

// Operands appends the addresses of the operands of a Global to rands and returns it.
func (v *Global) Operands(rands []*Value) []*Value { return rands }

// Operands appends the addresses of the operands of a Parameter to rands and returns it.
func (v *Parameter) Operands(rands []*Value) []*Value { return rands }
