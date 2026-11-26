package ir

import (
	"go/ast"
	"go/token"
	"go/types"
)

// EnclosingFunction returns the function that contains the syntax node denoted by path.
func EnclosingFunction(pkg *Package, path []ast.Node) *Function {
	fn := findEnclosingPackageLevelFunction(pkg, path)
	if fn == nil {
		return nil
	}

	n := len(path)
outer:
	for i := range path {
		if lit, ok := path[n-1-i].(*ast.FuncLit); ok {
			for _, anon := range fn.AnonFuncs {
				if anon.Pos() == lit.Type.Func {
					fn = anon
					continue outer
				}
			}
			return nil
		}
	}
	return fn
}

// HasEnclosingFunction returns true if the AST node denoted by path is contained within the declaration of some
// function or package-level variable.
func HasEnclosingFunction(pkg *Package, path []ast.Node) bool {
	return findEnclosingPackageLevelFunction(pkg, path) != nil
}

func findEnclosingPackageLevelFunction(pkg *Package, path []ast.Node) *Function {
	if n := len(path); n >= 2 {
		switch decl := path[n-2].(type) {
		case *ast.GenDecl:
			if decl.Tok == token.VAR && n >= 3 {
				return pkg.init
			}

		case *ast.FuncDecl:
			if decl.Recv == nil && decl.Name.Name == "init" {
				for _, b := range pkg.init.Blocks {
					for _, instr := range b.Instrs {
						if instr, ok := instr.(*Call); ok {
							if callee, ok := instr.Call.Value.(*Function); ok && callee.Pkg == pkg && callee.Pos() == decl.Name.NamePos {
								return callee
							}
						}
					}
				}
				return pkg.init
			}
			return findNamedFunc(pkg, decl.Name.NamePos)
		}
	}
	return nil
}

func findNamedFunc(pkg *Package, pos token.Pos) *Function {
	for _, mem := range pkg.Members {
		switch mem := mem.(type) {
		case *Function:
			if mem.Pos() == pos {
				return mem
			}
		case *Type:
			mset := pkg.Prog.MethodSets.MethodSet(types.NewPointer(mem.Type()))
			for i, n := 0, mset.Len(); i < n; i++ {
				obj := mset.At(i).Obj().(*types.Func)
				if obj.Pos() == pos {
					m := obj.Origin()
					return pkg.values[m].(*Function)
				}
			}
		}
	}
	return nil
}

// ValueForExpr returns the IR Value that corresponds to non-constant expression e.
func (f *Function) ValueForExpr(e ast.Expr) (value Value, isAddr bool) {
	e = ast.Unparen(e)
	entry, _ := f.lookupExpr(e)
	return entry.v, entry.isAddr
}

// Package returns the package of a Program.
func (prog *Program) Package(obj *types.Package) *Package {
	return prog.packages[obj]
}

func (prog *Program) packageLevelMember(obj types.Object) Member {
	if pkg, ok := prog.packages[obj.Pkg()]; ok {
		if pkg.lazy {
			return pkg.lazyMember(obj)
		}
		return pkg.values[obj]
	}
	return nil
}

func (p *Package) lazyMember(obj types.Object) Member {
	p.lazyMu.Lock()
	defer p.lazyMu.Unlock()
	if m, ok := p.values[obj]; ok {
		return m
	}
	if !p.declares(obj) {
		return nil
	}
	memberFromObject(p, obj, nil, "")
	return p.values[obj]
}

func (p *Package) declares(obj types.Object) bool {
	scope := p.Pkg.Scope()
	fn, ok := obj.(*types.Func)
	if !ok || fn.Signature().Recv() == nil {
		return scope.Lookup(obj.Name()) == obj
	}
	recv := fn.Signature().Recv().Type()
	if ptr, ok := recv.(*types.Pointer); ok {
		recv = ptr.Elem()
	}
	named, ok := types.Unalias(recv).(*types.Named)
	if !ok {
		return false
	}
	tn := named.Origin().Obj()
	if scope.Lookup(tn.Name()) != tn || tn.Type() != named.Origin() {
		return false
	}
	for i := range named.Origin().NumMethods() {
		if named.Origin().Method(i) == fn {
			return true
		}
	}
	return false
}

// FuncValue returns the SSA function or (non-interface) method denoted by the specified func symbol. It returns nil if
// the symbol denotes an interface method, or belongs to a package that was not created by prog.CreatePackage.
func (prog *Program) FuncValue(obj *types.Func) *Function {
	fn, _ := prog.packageLevelMember(obj).(*Function)
	return fn
}

// ConstValue returns the IR Value denoted by the source-level named constant obj.
func (prog *Program) ConstValue(obj *types.Const) *Const {

	if obj.Parent() == types.Universe {
		return NewConst(obj.Val(), obj.Type(), nil)
	}
	if v := prog.packageLevelMember(obj); v != nil {
		return v.(*NamedConst).Value
	}
	return NewConst(obj.Val(), obj.Type(), nil)
}

// VarValue returns the IR Value that corresponds to a specific identifier denoting the source-level named variable obj.
func (prog *Program) VarValue(obj *types.Var, pkg *Package, ref []ast.Node) (value Value, isAddr bool) {
	fn := EnclosingFunction(pkg, ref)
	if fn == nil {
		return
	}

	id := ref[0].(*ast.Ident)

	if id.Pos() == obj.Pos() {
		for _, param := range fn.Params {
			if param.Object() == obj {
				return param, false
			}
		}
	}

	if v, ok := fn.lookupExpr(id); ok {
		return v.v, v.isAddr
	}

	if v := prog.packageLevelMember(obj); v != nil {
		return v.(*Global), true
	}

	return
}
