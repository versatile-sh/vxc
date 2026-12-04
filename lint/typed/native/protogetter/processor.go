package protogetter

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/token"
	"go/types"
	"reflect"
	"strings"
)

type processor struct {
	info   *types.Info
	filter *posFilter
	cfg    *config

	to   strings.Builder
	from strings.Builder
	err  error
}

type result struct {
	from string
	to   string
}

func (r *result) skipped() bool {
	return r.from == r.to
}

func process(info *types.Info, filter *posFilter, n ast.Node, cfg *config) (*result, error) {
	p := &processor{info: info, filter: filter, cfg: cfg}
	return p.run(n)
}

func (c *processor) run(n ast.Node) (*result, error) {
	switch x := n.(type) {
	case *ast.AssignStmt:
		for i, s := range x.Lhs {
			c.filter.addPos(s.Pos())

			if se, ok := s.(*ast.StarExpr); ok {
				c.filter.addPos(se.X.Pos())
			}

			if len(x.Rhs) > i {
				value := x.Rhs[i]
				if se, ok := value.(*ast.SelectorExpr); ok {
					if hasPointerKeyWithoutPointerGetter(c.info, s, se) {
						c.filter.addPos(se.Sel.Pos())
					}
				}
			}
		}

	case *ast.IncDecStmt:
		c.filter.addPos(x.X.Pos())

	case *ast.UnaryExpr:
		if x.Op == token.AND {
			c.filter.addPos(x.X.Pos())
		}

	case *ast.KeyValueExpr:
		if se, ok := x.Value.(*ast.SelectorExpr); ok {
			if hasPointerKeyWithoutPointerGetter(c.info, x.Key, se) {
				c.filter.addPos(se.Sel.Pos())
			}
		}

	case *ast.CallExpr:
		if !c.cfg.replaceFirstArgInAppend && len(x.Args) > 0 {
			if v, ok := x.Fun.(*ast.Ident); ok && v.Name == "append" {
				c.filter.addPos(x.Args[0].Pos())
				break
			}
		}

		switch fun := x.Fun.(type) {
		case *ast.Ident:
			if len(x.Args) == 0 {
				return &result{}, nil
			}

			if fun.Obj == nil || fun.Obj.Kind != ast.Fun {
				return &result{}, nil
			}

			decl, ok := fun.Obj.Decl.(*ast.FuncDecl)
			if !ok || decl.Type == nil {
				return &result{}, nil
			}

			c.filterOptionalProtoSelectorExpr(x.Args)

		case *ast.SelectorExpr:
			c.filterOptionalProtoSelectorExpr(x.Args)

			if !isProtoMessage(c.info, fun.X) {
				return &result{}, nil
			}

			c.processInner(x)

		default:
			return &result{}, nil
		}

	case *ast.SelectorExpr:
		if !isProtoMessage(c.info, x.X) {
			return &result{}, nil
		}

		c.processInner(x)

	case *ast.StarExpr:
		f, ok := x.X.(*ast.SelectorExpr)
		if !ok {
			return &result{}, nil
		}

		if !isProtoMessage(c.info, f.X) {
			return &result{}, nil
		}

		c.writeFrom("*")
		c.processInner(x.X)

	case *ast.BinaryExpr:
		if x.Op != token.EQL && x.Op != token.NEQ {
			return &result{}, nil
		}

		xIdent, xOk := x.X.(*ast.Ident)
		yIdent, yOk := x.Y.(*ast.Ident)

		xIsNil := xOk && xIdent.Name == "nil"
		yIsNil := yOk && yIdent.Name == "nil"

		if !xIsNil && !yIsNil {
			return &result{}, nil
		}

		var expr ast.Expr
		if xIsNil {
			expr = x.Y
		} else {
			expr = x.X
		}

		se, ok := expr.(*ast.SelectorExpr)
		if !ok {
			return &result{}, nil
		}

		if !isProtoMessage(c.info, se.X) {
			return &result{}, nil
		}

		hasPointer, ok := getterResultHasPointer(c.info, se.X, se.Sel.Name)
		if !ok || hasPointer {
			return &result{}, nil
		}

		c.filter.addPos(x.X.Pos())

	case *ast.DeclStmt:
		decl, ok := x.Decl.(*ast.GenDecl)
		if !ok {
			return &result{}, nil
		}

		for _, spec := range decl.Specs {
			vSpec, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}

			_, ok = vSpec.Type.(*ast.StarExpr)
			if !ok {
				continue
			}

			for _, ve := range vSpec.Values {
				c.filter.addPos(ve.Pos())
			}
		}

	case *ast.ReturnStmt:
		c.filterOptionalProtoSelectorExpr(x.Results)

	default:
		return nil, fmt.Errorf("not implemented for type: %s (%s)", reflect.TypeOf(x), formatNode(n))
	}

	if c.err != nil {
		return nil, c.err
	}

	return &result{from: c.from.String(), to: c.to.String()}, nil
}

func (c *processor) filterOptionalProtoSelectorExpr(args []ast.Expr) {
	for _, arg := range args {
		a, ok := arg.(*ast.SelectorExpr)
		if !ok {
			continue
		}

		if !isProtoMessage(c.info, a.X) {
			continue
		}

		if !isOptionalProto(c.info, a) {
			continue
		}

		c.filter.addPos(a.Sel.Pos())
	}
}

func (c *processor) processInner(expr ast.Expr) {
	switch x := expr.(type) {
	case *ast.Ident:
		c.write(x.Name)

	case *ast.BasicLit:
		c.write(x.Value)

	case *ast.UnaryExpr:
		if x.Op == token.AND {
			c.write(formatNode(x))
			return
		}

		c.write(x.Op.String())
		c.processInner(x.X)

	case *ast.SelectorExpr:
		c.processInner(x.X)
		c.write(".")

		if methodIsExists(c.info, x.X, "Get"+x.Sel.Name) &&
			!c.filter.isFiltered(x.Sel.Pos()) &&
			isProtoMessage(c.info, x.X) {
			c.writeFrom(x.Sel.Name)
			c.writeTo("Get" + x.Sel.Name + "()")
			return
		}

		c.write(x.Sel.Name)

	case *ast.CallExpr:
		c.processInner(x.Fun)
		c.write("(")
		for i, arg := range x.Args {
			if i > 0 {
				c.write(",")
			}
			c.processInner(arg)
		}
		c.write(")")

	case *ast.IndexExpr:
		c.processInner(x.X)
		c.write("[")
		c.processInner(x.Index)
		c.write("]")

	case *ast.BinaryExpr:
		c.processInner(x.X)
		c.write(x.Op.String())
		c.processInner(x.Y)

	case *ast.ParenExpr:
		c.write("(")
		c.processInner(x.X)
		c.write(")")

	case *ast.StarExpr:
		c.write("*")
		c.processInner(x.X)

	case *ast.CompositeLit, *ast.TypeAssertExpr, *ast.ArrayType, *ast.FuncLit, *ast.SliceExpr, *ast.MapType:
		c.write(formatNode(x))

	default:
		c.err = fmt.Errorf("processInner: not implemented for type: %s", reflect.TypeOf(x))
	}
}

func (c *processor) write(s string) {
	c.writeTo(s)
	c.writeFrom(s)
}

func (c *processor) writeTo(s string) {
	c.to.WriteString(s)
}

func (c *processor) writeFrom(s string) {
	c.from.WriteString(s)
}

func isProtoMessage(info *types.Info, expr ast.Expr) bool {
	const protoV2Method = "ProtoReflect"
	if methodIsExists(info, expr, protoV2Method) {
		return true
	}

	const protoV1Method = "ProtoMessage"
	if methodIsExists(info, expr, protoV1Method) {
		const protocGenGoGoMethod = "MarshalToSizedBuffer"
		return !methodIsExists(info, expr, protocGenGoGoMethod)
	}

	return false
}

func isOptionalProto(info *types.Info, a *ast.SelectorExpr) bool {
	_, isPtrArg := info.TypeOf(a).Underlying().(*types.Pointer)
	if !isPtrArg {
		return false
	}

	getterHasPointer, _ := getterResultHasPointer(info, a.X, a.Sel.Name)
	return !getterHasPointer
}

func typesNamed(info *types.Info, x ast.Expr) (*types.Named, bool) {
	if info == nil {
		return nil, false
	}

	t := info.TypeOf(x)
	if t == nil {
		return nil, false
	}

	ptr, ok := t.Underlying().(*types.Pointer)
	if ok {
		t = ptr.Elem()
	}

	named, ok := types.Unalias(t).(*types.Named)
	if !ok {
		return nil, false
	}
	return named, true
}

func methodIsExists(info *types.Info, x ast.Expr, name string) bool {
	named, ok := typesNamed(info, x)
	if !ok {
		return false
	}

	for i := 0; i < named.NumMethods(); i++ {
		if named.Method(i).Name() == name {
			return true
		}
	}
	return false
}

func getterResultHasPointer(info *types.Info, x ast.Expr, name string) (hasPointer, ok bool) {
	named, ok := typesNamed(info, x)
	if !ok {
		return false, false
	}

	for i := 0; i < named.NumMethods(); i++ {
		method := named.Method(i)
		if method.Name() != "Get"+name {
			continue
		}

		var sig *types.Signature
		sig, ok = method.Type().(*types.Signature)
		if !ok {
			return false, false
		}

		results := sig.Results()
		if results.Len() == 0 {
			return false, false
		}

		_, ok = results.At(0).Type().(*types.Pointer)
		if !ok {
			return false, true
		}
		return true, true
	}
	return false, false
}

func hasPointerKeyWithoutPointerGetter(info *types.Info, key ast.Expr, value *ast.SelectorExpr) bool {
	_, isPtr := info.TypeOf(key).(*types.Pointer)
	if !isPtr {
		return false
	}

	getterHasPointer, ok := getterResultHasPointer(info, value.X, value.Sel.Name)
	if !ok {
		return false
	}
	return !getterHasPointer
}

func formatNode(node ast.Node) string {
	buf := new(bytes.Buffer)
	if err := format.Node(buf, token.NewFileSet(), node); err != nil {
		return ""
	}
	return buf.String()
}
