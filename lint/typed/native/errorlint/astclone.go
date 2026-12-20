package errorlint

import "go/ast"

type cloner struct {
	rename map[*ast.Ident]string
}

func cloneStmts(stmts []ast.Stmt, rename map[*ast.Ident]string) []ast.Stmt {
	c := cloner{rename: rename}
	return c.stmts(stmts)
}

func mapSlice[T any](xs []T, f func(T) T) []T {
	if xs == nil {
		return nil
	}
	out := make([]T, len(xs))
	for i, x := range xs {
		out[i] = f(x)
	}
	return out
}

func (c cloner) ident(id *ast.Ident) *ast.Ident {
	if id == nil {
		return nil
	}
	n := *id
	if name, ok := c.rename[id]; ok {
		n.Name = name
	}
	return &n
}

func (c cloner) idents(ids []*ast.Ident) []*ast.Ident {
	return mapSlice(ids, c.ident)
}

func (c cloner) exprs(xs []ast.Expr) []ast.Expr {
	return mapSlice(xs, c.expr)
}

func (c cloner) stmts(xs []ast.Stmt) []ast.Stmt {
	return mapSlice(xs, c.stmt)
}

func (c cloner) field(f *ast.Field) *ast.Field {
	if f == nil {
		return nil
	}
	n := *f
	n.Names = c.idents(f.Names)
	n.Type = c.expr(f.Type)
	return &n
}

func (c cloner) fieldList(l *ast.FieldList) *ast.FieldList {
	if l == nil {
		return nil
	}
	n := *l
	n.List = mapSlice(l.List, c.field)
	return &n
}

func (c cloner) funcType(t *ast.FuncType) *ast.FuncType {
	if t == nil {
		return nil
	}
	n := *t
	n.TypeParams = c.fieldList(t.TypeParams)
	n.Params = c.fieldList(t.Params)
	n.Results = c.fieldList(t.Results)
	return &n
}

func (c cloner) block(b *ast.BlockStmt) *ast.BlockStmt {
	if b == nil {
		return nil
	}
	n := *b
	n.List = c.stmts(b.List)
	return &n
}

func (c cloner) call(x *ast.CallExpr) *ast.CallExpr {
	if x == nil {
		return nil
	}
	n := *x
	n.Fun = c.expr(x.Fun)
	n.Args = c.exprs(x.Args)
	return &n
}

func (c cloner) expr(e ast.Expr) ast.Expr {
	switch x := e.(type) {
	case nil:
		return nil
	case *ast.Ident:
		return c.ident(x)
	case *ast.BadExpr:
		n := *x
		return &n
	case *ast.BasicLit:
		n := *x
		return &n
	case *ast.Ellipsis:
		n := *x
		n.Elt = c.expr(x.Elt)
		return &n
	case *ast.FuncLit:
		n := *x
		n.Type = c.funcType(x.Type)
		n.Body = c.block(x.Body)
		return &n
	case *ast.CompositeLit:
		n := *x
		n.Type = c.expr(x.Type)
		n.Elts = c.exprs(x.Elts)
		return &n
	case *ast.ParenExpr:
		n := *x
		n.X = c.expr(x.X)
		return &n
	case *ast.SelectorExpr:
		n := *x
		n.X = c.expr(x.X)
		n.Sel = c.ident(x.Sel)
		return &n
	case *ast.IndexExpr:
		n := *x
		n.X = c.expr(x.X)
		n.Index = c.expr(x.Index)
		return &n
	case *ast.IndexListExpr:
		n := *x
		n.X = c.expr(x.X)
		n.Indices = c.exprs(x.Indices)
		return &n
	case *ast.SliceExpr:
		n := *x
		n.X = c.expr(x.X)
		n.Low = c.expr(x.Low)
		n.High = c.expr(x.High)
		n.Max = c.expr(x.Max)
		return &n
	case *ast.TypeAssertExpr:
		n := *x
		n.X = c.expr(x.X)
		n.Type = c.expr(x.Type)
		return &n
	case *ast.CallExpr:
		return c.call(x)
	case *ast.StarExpr:
		n := *x
		n.X = c.expr(x.X)
		return &n
	case *ast.UnaryExpr:
		n := *x
		n.X = c.expr(x.X)
		return &n
	case *ast.BinaryExpr:
		n := *x
		n.X = c.expr(x.X)
		n.Y = c.expr(x.Y)
		return &n
	case *ast.KeyValueExpr:
		n := *x
		n.Key = c.expr(x.Key)
		n.Value = c.expr(x.Value)
		return &n
	case *ast.ArrayType:
		n := *x
		n.Len = c.expr(x.Len)
		n.Elt = c.expr(x.Elt)
		return &n
	case *ast.StructType:
		n := *x
		n.Fields = c.fieldList(x.Fields)
		return &n
	case *ast.FuncType:
		return c.funcType(x)
	case *ast.InterfaceType:
		n := *x
		n.Methods = c.fieldList(x.Methods)
		return &n
	case *ast.MapType:
		n := *x
		n.Key = c.expr(x.Key)
		n.Value = c.expr(x.Value)
		return &n
	case *ast.ChanType:
		n := *x
		n.Value = c.expr(x.Value)
		return &n
	default:
		return x
	}
}

func (c cloner) stmt(s ast.Stmt) ast.Stmt {
	switch x := s.(type) {
	case nil:
		return nil
	case *ast.BadStmt:
		n := *x
		return &n
	case *ast.DeclStmt:
		n := *x
		n.Decl = c.decl(x.Decl)
		return &n
	case *ast.EmptyStmt:
		n := *x
		return &n
	case *ast.LabeledStmt:
		n := *x
		n.Label = c.ident(x.Label)
		n.Stmt = c.stmt(x.Stmt)
		return &n
	case *ast.ExprStmt:
		n := *x
		n.X = c.expr(x.X)
		return &n
	case *ast.SendStmt:
		n := *x
		n.Chan = c.expr(x.Chan)
		n.Value = c.expr(x.Value)
		return &n
	case *ast.IncDecStmt:
		n := *x
		n.X = c.expr(x.X)
		return &n
	case *ast.AssignStmt:
		n := *x
		n.Lhs = c.exprs(x.Lhs)
		n.Rhs = c.exprs(x.Rhs)
		return &n
	case *ast.GoStmt:
		n := *x
		n.Call = c.call(x.Call)
		return &n
	case *ast.DeferStmt:
		n := *x
		n.Call = c.call(x.Call)
		return &n
	case *ast.ReturnStmt:
		n := *x
		n.Results = c.exprs(x.Results)
		return &n
	case *ast.BranchStmt:
		n := *x
		n.Label = c.ident(x.Label)
		return &n
	case *ast.BlockStmt:
		return c.block(x)
	case *ast.IfStmt:
		n := *x
		n.Init = c.stmt(x.Init)
		n.Cond = c.expr(x.Cond)
		n.Body = c.block(x.Body)
		n.Else = c.stmt(x.Else)
		return &n
	case *ast.CaseClause:
		n := *x
		n.List = c.exprs(x.List)
		n.Body = c.stmts(x.Body)
		return &n
	case *ast.SwitchStmt:
		n := *x
		n.Init = c.stmt(x.Init)
		n.Tag = c.expr(x.Tag)
		n.Body = c.block(x.Body)
		return &n
	case *ast.TypeSwitchStmt:
		n := *x
		n.Init = c.stmt(x.Init)
		n.Assign = c.stmt(x.Assign)
		n.Body = c.block(x.Body)
		return &n
	case *ast.CommClause:
		n := *x
		n.Comm = c.stmt(x.Comm)
		n.Body = c.stmts(x.Body)
		return &n
	case *ast.SelectStmt:
		n := *x
		n.Body = c.block(x.Body)
		return &n
	case *ast.ForStmt:
		n := *x
		n.Init = c.stmt(x.Init)
		n.Cond = c.expr(x.Cond)
		n.Post = c.stmt(x.Post)
		n.Body = c.block(x.Body)
		return &n
	case *ast.RangeStmt:
		n := *x
		n.Key = c.expr(x.Key)
		n.Value = c.expr(x.Value)
		n.X = c.expr(x.X)
		n.Body = c.block(x.Body)
		return &n
	default:
		return x
	}
}

func (c cloner) decl(d ast.Decl) ast.Decl {
	switch x := d.(type) {
	case nil:
		return nil
	case *ast.BadDecl:
		n := *x
		return &n
	case *ast.GenDecl:
		n := *x
		n.Specs = mapSlice(x.Specs, c.spec)
		return &n
	case *ast.FuncDecl:
		n := *x
		n.Recv = c.fieldList(x.Recv)
		n.Name = c.ident(x.Name)
		n.Type = c.funcType(x.Type)
		n.Body = c.block(x.Body)
		return &n
	default:
		return x
	}
}

func (c cloner) spec(s ast.Spec) ast.Spec {
	switch x := s.(type) {
	case nil:
		return nil
	case *ast.ImportSpec:
		n := *x
		n.Name = c.ident(x.Name)
		return &n
	case *ast.ValueSpec:
		n := *x
		n.Names = c.idents(x.Names)
		n.Type = c.expr(x.Type)
		n.Values = c.exprs(x.Values)
		return &n
	case *ast.TypeSpec:
		n := *x
		n.Name = c.ident(x.Name)
		n.TypeParams = c.fieldList(x.TypeParams)
		n.Type = c.expr(x.Type)
		return &n
	default:
		return x
	}
}
