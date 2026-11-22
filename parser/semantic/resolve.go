// Package semantic is vxc_parser's semantic layer: scopes, symbols and identifier resolution over the node store, file
// level and without types, with go/parser's object resolution as its reference.
package semantic

import (
	"github.com/versatile-sh/vxc/parser/ast"
	"github.com/versatile-sh/vxc/parser/scan"
)

// Kind is the kind of a symbol, with go/ast's ObjKind values.
type Kind uint8

// The symbol kinds.
const (
	Bad Kind = iota
	Pkg
	Con
	Typ
	Var
	Fun
	Lbl
)

var kindNames = [...]string{"bad", "package", "const", "type", "var", "func", "label"}

// String returns go/ast's name of the kind.
func (k Kind) String() string { return kindNames[k] }

const maxScopeDepth = 1e3

// Info is one file's resolution: symbol i is Kind[i], declared by identifier Ident[i] named Name[i] in node Decl[i] (a
// RangeStmt for range variables) with Data[i]; Obj[id] is identifier id's symbol+1, 0 for none, -1 when unresolved.
type Info struct {
	Kind       []Kind
	Ident      []ast.NodeID
	Name       []uint32
	Decl       []ast.NodeID
	Data       []int32
	Obj        []int32
	Unresolved []ast.NodeID
	TooDeep    bool
}

type scope map[uint32]int32

// Resolver resolves files one at a time and reuses its buffers; it is not safe for concurrent use.
type Resolver struct {
	f       *ast.File
	info    *Info
	scopes  []scope
	labels  []scope
	targets [][]ast.NodeID
	pending []ast.NodeID
	depth   int
}

type tooDeep struct{}

const unresolvedMark = -1

// Resolve fills info with the scopes go/parser would build for f: what each identifier refers to in the file, and the
// identifiers left for the package or the universe. Lazy bodies are not entered.
func (r *Resolver) Resolve(f *ast.File, info *Info) {
	r.f, r.info = f, info
	info.Kind, info.Ident, info.Name, info.Decl, info.Data = info.Kind[:0], info.Ident[:0], info.Name[:0], info.Decl[:0], info.Data[:0]
	info.Unresolved, info.TooDeep = info.Unresolved[:0], false
	if cap(info.Obj) < f.Len() {
		info.Obj = make([]int32, f.Len())
	} else {
		info.Obj = info.Obj[:f.Len()]
		clear(info.Obj)
	}
	r.scopes, r.labels, r.targets, r.pending = r.scopes[:0], r.labels[:0], r.targets[:0], r.pending[:0]
	r.depth = 1
	if f.Aborted || f.Len() < 2 {
		return
	}
	defer func() {
		if rec := recover(); rec != nil {
			if _, ok := rec.(tooDeep); !ok {
				panic(rec)
			}
			info.TooDeep = true
		}
	}()
	r.scopes = append(r.scopes, scope{})
	for _, d := range f.Root(1).Decls() {
		r.walk(d)
	}
	pkg := r.scopes[0]
	for _, id := range r.pending {
		if sym, ok := pkg[r.name(id)]; ok {
			info.Obj[id] = sym + 1
		} else {
			info.Unresolved = append(info.Unresolved, id)
		}
	}
}

func (r *Resolver) name(id ast.NodeID) uint32 { return r.f.Ident(id).NameID() }

func (r *Resolver) openScope() {
	r.depth++
	if r.depth > maxScopeDepth {
		panic(tooDeep{})
	}
	r.scopes = append(r.scopes, scope{})
}

func (r *Resolver) closeScope() {
	r.depth--
	r.scopes = r.scopes[:len(r.scopes)-1]
}

func (r *Resolver) top() scope { return r.scopes[len(r.scopes)-1] }

func (r *Resolver) newSymbol(kind Kind, ident, decl ast.NodeID, data int32) int32 {
	in := r.info
	name := r.name(ident)
	in.Ident = append(in.Ident, ident)
	in.Kind = append(in.Kind, kind)
	in.Name = append(in.Name, name)
	in.Decl = append(in.Decl, decl)
	in.Data = append(in.Data, data)
	return int32(len(in.Kind) - 1)
}

func (r *Resolver) declare(decl ast.NodeID, data int32, s scope, kind Kind, idents ...ast.NodeID) {
	for _, id := range idents {
		name := r.name(id)
		sym := r.newSymbol(kind, id, decl, data)
		if r.f.Kind[decl] != ast.KindIdent {
			r.info.Obj[id] = sym + 1
		}
		if name != ast.Blank {
			if _, ok := s[name]; !ok {
				s[name] = sym
			}
		}
	}
}

func (r *Resolver) shortVarDecl(decl ast.NodeID, lhs []ast.NodeID) {
	top := r.top()
	for _, x := range lhs {
		if r.f.Kind[x] != ast.KindIdent {
			continue
		}
		name := r.name(x)
		sym := r.newSymbol(Var, x, decl, -1)
		r.info.Obj[x] = sym + 1
		if name == ast.Blank {
			continue
		}
		if alt, ok := top[name]; ok {
			r.info.Obj[x] = alt + 1
		} else {
			top[name] = sym
		}
	}
}

func (r *Resolver) resolve(id ast.NodeID, collect bool) {
	name := r.name(id)
	if name == ast.Blank {
		return
	}
	for i := len(r.scopes) - 1; i >= 0; i-- {
		if sym, ok := r.scopes[i][name]; ok {
			if r.f.Kind[r.info.Decl[sym]] != ast.KindIdent {
				r.info.Obj[id] = sym + 1
			}
			return
		}
	}
	if collect {
		r.info.Obj[id] = unresolvedMark
		r.pending = append(r.pending, id)
	}
}

func (r *Resolver) walkList(ids []ast.NodeID) {
	for _, id := range ids {
		r.walk(id)
	}
}

func (r *Resolver) walkLHS(ids []ast.NodeID) {
	for _, x := range ids {
		for r.f.Kind[x] == ast.KindParenExpr {
			x = r.f.ParenExpr(x).X()
		}
		if x != 0 && r.f.Kind[x] != ast.KindIdent {
			r.walk(x)
		}
	}
}

func (r *Resolver) walk(id ast.NodeID) {
	if id == 0 {
		return
	}
	f := r.f
	switch f.Kind[id] {
	case ast.KindIdent:
		r.resolve(id, true)
	case ast.KindFuncLit:
		n := f.FuncLit(id)
		r.openScope()
		r.walkFuncType(n.Type())
		r.walkBody(n.Body())
		r.closeScope()
	case ast.KindSelectorExpr:
		r.walk(f.SelectorExpr(id).X())
	case ast.KindStructType:
		r.openScope()
		r.walkFieldList(f.StructType(id).Fields(), Var)
		r.closeScope()
	case ast.KindFuncType:
		r.openScope()
		r.walkFuncType(id)
		r.closeScope()
	case ast.KindCompositeLit:
		n := f.CompositeLit(id)
		r.walk(n.Type())
		for _, e := range n.Elts() {
			if f.Kind[e] != ast.KindKeyValueExpr {
				r.walk(e)
				continue
			}
			kv := f.KeyValueExpr(e)
			if f.Kind[kv.Key()] == ast.KindIdent {
				r.resolve(kv.Key(), false)
			} else {
				r.walk(kv.Key())
			}
			r.walk(kv.Value())
		}
	case ast.KindInterfaceType:
		r.openScope()
		r.walkFieldList(f.InterfaceType(id).Methods(), Fun)
		r.closeScope()
	case ast.KindLabeledStmt:
		n := f.LabeledStmt(id)
		r.declare(id, -1, r.labels[len(r.labels)-1], Lbl, n.Label())
		r.walk(n.Stmt())
	case ast.KindAssignStmt:
		n := f.AssignStmt(id)
		r.walkList(n.Rhs())
		if f.TokKind[n.Tok()] == scan.Define {
			r.shortVarDecl(id, n.Lhs())
		} else {
			r.walkList(n.Lhs())
		}
	case ast.KindBranchStmt:
		n := f.BranchStmt(id)
		if f.TokKind[n.Tok()] != scan.Fallthrough && n.Label() != 0 {
			d := len(r.targets) - 1
			r.targets[d] = append(r.targets[d], n.Label())
		}
	case ast.KindBlockStmt:
		r.openScope()
		r.walkList(f.BlockStmt(id).List())
		r.closeScope()
	case ast.KindIfStmt:
		n := f.IfStmt(id)
		r.openScope()
		r.walk(n.Init())
		r.walk(n.Cond())
		r.walk(n.Body())
		r.walk(n.Else())
		r.closeScope()
	case ast.KindCaseClause:
		n := f.CaseClause(id)
		r.walkList(n.List())
		r.openScope()
		r.walkList(n.Body())
		r.closeScope()
	case ast.KindSwitchStmt:
		n := f.SwitchStmt(id)
		r.openScope()
		r.walk(n.Init())
		opened := false
		if n.Tag() != 0 {
			if n.Init() != 0 {
				r.openScope()
				opened = true
			}
			r.walk(n.Tag())
		}
		if n.Body() != 0 {
			r.walkList(f.BlockStmt(n.Body()).List())
		}
		if opened {
			r.closeScope()
		}
		r.closeScope()
	case ast.KindTypeSwitchStmt:
		n := f.TypeSwitchStmt(id)
		opened := false
		if n.Init() != 0 {
			r.openScope()
			opened = true
			r.walk(n.Init())
		}
		r.openScope()
		r.walk(n.Assign())
		if n.Body() != 0 {
			r.walkList(f.BlockStmt(n.Body()).List())
		}
		r.closeScope()
		if opened {
			r.closeScope()
		}
	case ast.KindCommClause:
		n := f.CommClause(id)
		r.openScope()
		r.walk(n.Comm())
		r.walkList(n.Body())
		r.closeScope()
	case ast.KindSelectStmt:
		if b := f.SelectStmt(id).Body(); b != 0 {
			r.walkList(f.BlockStmt(b).List())
		}
	case ast.KindForStmt:
		n := f.ForStmt(id)
		r.openScope()
		r.walk(n.Init())
		r.walk(n.Cond())
		r.walk(n.Post())
		r.walk(n.Body())
		r.closeScope()
	case ast.KindRangeStmt:
		r.walkRange(id)
	case ast.KindGenDecl:
		r.walkGenDecl(id)
	case ast.KindFuncDecl:
		r.walkFuncDecl(id)
	default:
		f.Children(id, r.walk)
	}
}

func (r *Resolver) walkRange(id ast.NodeID) {
	f := r.f
	n := f.RangeStmt(id)
	r.openScope()
	r.walk(n.X())
	var lhs []ast.NodeID
	if n.Key() != 0 {
		lhs = append(lhs, n.Key())
	}
	if n.Value() != 0 {
		lhs = append(lhs, n.Value())
	}
	if len(lhs) > 0 {
		if n.TokPos() != ast.NoTok && f.TokKind[n.TokPos()] == scan.Define {
			r.walkLHS(lhs)
			r.shortVarDecl(id, lhs)
		} else {
			r.walkList(lhs)
		}
	}
	r.walk(n.Body())
	r.closeScope()
}

func (r *Resolver) walkGenDecl(id ast.NodeID) {
	f := r.f
	n := f.GenDecl(id)
	opened := 0
	switch f.TokKind[n.Tok()] {
	case scan.Const, scan.Var:
		kind := Con
		if f.TokKind[n.Tok()] == scan.Var {
			kind = Var
		}
		for i, spec := range n.Specs() {
			s := f.ValueSpec(spec)
			r.walkList(s.Values())
			r.walk(s.Type())
			r.declare(spec, int32(i), r.top(), kind, s.Names()...)
		}
	case scan.Type:
		for _, spec := range n.Specs() {
			s := f.TypeSpec(spec)
			r.declare(spec, -1, r.top(), Typ, s.Name())
			if s.TypeParams() != 0 {
				r.openScope()
				opened++
				r.walkTParams(s.TypeParams())
			}
			r.walk(s.Type())
		}
	}
	for range opened {
		r.closeScope()
	}
}

func (r *Resolver) walkFuncDecl(id ast.NodeID) {
	f := r.f
	n := f.FuncDecl(id)
	typ := f.FuncType(n.Type())
	r.openScope()
	r.walkRecv(n.Recv())
	if typ.TypeParams() != 0 {
		r.walkTParams(typ.TypeParams())
	}
	r.resolveList(typ.Params())
	r.resolveList(typ.Results())
	r.declareList(n.Recv(), Var)
	r.declareList(typ.Params(), Var)
	r.declareList(typ.Results(), Var)
	r.walkBody(n.Body())
	r.closeScope()
	if n.Recv() == 0 && string(f.Name(r.name(n.Name()))) != "init" {
		r.declare(id, -1, r.scopes[0], Fun, n.Name())
	}
}

func (r *Resolver) walkFuncType(id ast.NodeID) {
	typ := r.f.FuncType(id)
	r.resolveList(typ.Params())
	r.resolveList(typ.Results())
	r.declareList(typ.Params(), Var)
	r.declareList(typ.Results(), Var)
}

func (r *Resolver) resolveList(list ast.NodeID) {
	if list == 0 {
		return
	}
	for _, fl := range r.f.FieldList(list).List() {
		r.walk(r.f.Field(fl).Type())
	}
}

func (r *Resolver) declareList(list ast.NodeID, kind Kind) {
	if list == 0 {
		return
	}
	for _, fl := range r.f.FieldList(list).List() {
		r.declare(fl, -1, r.top(), kind, r.f.Field(fl).Names()...)
	}
}

func (r *Resolver) walkRecv(recv ast.NodeID) {
	f := r.f
	if recv == 0 {
		return
	}
	list := f.FieldList(recv).List()
	if len(list) == 0 {
		return
	}
	typ := f.Field(list[0]).Type()
	if f.Kind[typ] == ast.KindStarExpr {
		typ = f.StarExpr(typ).X()
	}
	var declare []ast.NodeID
	var resolve []ast.NodeID
	switch f.Kind[typ] {
	case ast.KindIndexExpr:
		x := f.IndexExpr(typ)
		declare = []ast.NodeID{x.Index()}
		resolve = append(resolve, x.X())
	case ast.KindIndexListExpr:
		x := f.IndexListExpr(typ)
		declare = x.Indices()
		resolve = append(resolve, x.X())
	default:
		resolve = append(resolve, typ)
	}
	for _, e := range declare {
		if f.Kind[e] == ast.KindIdent {
			r.declare(e, -1, r.top(), Typ, e)
		} else {
			resolve = append(resolve, e)
		}
	}
	for _, e := range resolve {
		r.walk(e)
	}
	for _, fl := range list[1:] {
		r.walk(f.Field(fl).Type())
	}
}

func (r *Resolver) walkFieldList(list ast.NodeID, kind Kind) {
	if list == 0 {
		return
	}
	r.resolveList(list)
	r.declareList(list, kind)
}

func (r *Resolver) walkTParams(list ast.NodeID) {
	r.declareList(list, Typ)
	r.resolveList(list)
}

func (r *Resolver) walkBody(body ast.NodeID) {
	if body == 0 {
		return
	}
	b := r.f.BlockStmt(body)
	r.labels = append(r.labels, scope{})
	r.targets = append(r.targets, nil)
	if b.Lazy()&1 == 0 {
		r.walkList(b.List())
	}
	n := len(r.targets) - 1
	labels := r.labels[len(r.labels)-1]
	for _, id := range r.targets[n] {
		if sym, ok := labels[r.name(id)]; ok {
			r.info.Obj[id] = sym + 1
		}
	}
	r.targets = r.targets[:n]
	r.labels = r.labels[:len(r.labels)-1]
}

// Of returns the symbol identifier node id refers to, and false when it refers to none in the file.
func (in *Info) Of(id ast.NodeID) (int32, bool) {
	o := in.Obj[id]
	return o - 1, o > 0
}

// IsUnresolved reports whether identifier node id names nothing declared in the file: a package-level name of another
// file, an imported package, a dot-imported name or a predeclared one. Selected names and literal keys are never.
func (in *Info) IsUnresolved(id ast.NodeID) bool { return in.Obj[id] == unresolvedMark }

// Declares reports whether identifier node id is the one that declares its symbol.
func (in *Info) Declares(id ast.NodeID) bool {
	sym, ok := in.Of(id)
	return ok && in.Ident[sym] == id
}
