package exhaustive

import (
	"cmp"
	"go/ast"
	"go/token"
	"go/types"
	"iter"
	"maps"
	"reflect"
	"slices"
	"sync"

	"golang.org/x/tools/go/analysis"
)

func enumeratedAnalyzer(o enumOptions) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "enumerated",
		Doc:  "find declarations of enumerated types and enumerated constants",
		Run: func(pass *analysis.Pass) (any, error) {
			return runEnumerated(pass, o)
		},
		ResultType: reflect.TypeFor[enumResult](),
		FactTypes:  []analysis.Fact{new(isEnumeratedFact), new(constantValueFact)},
	}
}

type enumResult func() map[*types.Named][]*types.Const

func runEnumerated(pass *analysis.Pass, o enumOptions) (any, error) {
	find(pass, &o)

	return enumResult(sync.OnceValue(func() map[*types.Named][]*types.Const {
		m := make(map[*types.Named][]*types.Const)
		for _, f := range pass.AllObjectFacts() {
			switch ff := f.Fact.(type) {
			case *isEnumeratedFact:
				switch ff.Kind {
				case "constant":
					c := f.Object.(*types.Const)
					t := c.Type().(*types.Named)
					m[t] = append(m[t], c)
				}
			}
		}
		return m
	})), nil
}

type enumOptions struct {
	requirePkgLevel bool
	requireIota     bool
	rejectBitwise   bool
}

var bitwiseOps = map[token.Token]struct{}{
	token.AND:     {},
	token.OR:      {},
	token.XOR:     {},
	token.SHL:     {},
	token.SHR:     {},
	token.AND_NOT: {},
}

func find(pass *analysis.Pass, opts *enumOptions) {
	var (
		valueExprs       = make(map[*types.Const]ast.Expr)
		enumeratedConsts []*types.Const
	)

	for _, file := range pass.Files {
		v, e := findConsts(pass, file, opts)
		maps.Copy(valueExprs, v)
		enumeratedConsts = append(enumeratedConsts, e...)
	}

	if opts.requireIota || opts.rejectBitwise {
		localFacts := make(map[*types.Const]*constantValueFact)
		for c, expr := range valueExprs {
			fact := &constantValueFact{
				Version: 1,
				Bitwise: constantExpressionUsesBitwise(pass, expr, valueExprs),
				Iota:    constantExpressionUsesIota(pass, expr, valueExprs),
			}
			localFacts[c] = fact
			pass.ExportObjectFact(c, fact)
		}
		if opts.requireIota {
			enumeratedConsts = slices.DeleteFunc(enumeratedConsts, func(c *types.Const) bool { return !localFacts[c].Iota })
		}
		if opts.rejectBitwise {
			enumeratedConsts = slices.DeleteFunc(enumeratedConsts, func(c *types.Const) bool { return localFacts[c].Bitwise })
		}
	}

	m := make(map[*types.Named][]*types.Const)
	for _, c := range enumeratedConsts {
		t := c.Type().(*types.Named)
		m[t] = append(m[t], c)
	}

	order := declarationOrder(pass.Fset, enumeratedConsts)
	for t, cs := range m {
		pass.ExportObjectFact(t.Obj(), &isEnumeratedFact{Version: 1, Kind: "type"})
		for _, c := range cs {
			at := pass.Fset.Position(c.Pos())
			pass.ExportObjectFact(c, &isEnumeratedFact{Version: 1, Kind: "constant", File: at.Filename, Order: order[c]})
		}
	}
}

func declarationOrder(fset *token.FileSet, consts []*types.Const) map[*types.Const]int {
	sorted := slices.SortedFunc(slices.Values(consts), func(a, b *types.Const) int { return cmp.Compare(a.Pos(), b.Pos()) })
	order := make(map[*types.Const]int, len(sorted))
	n, line := 0, 0
	for _, c := range sorted {
		n++
		if at := fset.Position(c.Pos()).Line; at != line {
			n, line = n+1, at
		}
		order[c] = n
	}
	return order
}

func findConsts(pass *analysis.Pass, file *ast.File, opts *enumOptions) (map[*types.Const]ast.Expr, []*types.Const) {
	var (
		resultValues = make(map[*types.Const]ast.Expr)
		resultConsts []*types.Const
	)

	for decl := range genDecls(file, opts) {
		if decl.Tok != token.CONST {
			continue
		}
		var last []ast.Expr
		for _, spec := range decl.Specs {
			spec := spec.(*ast.ValueSpec)

			var values []ast.Expr
			if spec.Values == nil {
				values = last
			} else {
				values, last = spec.Values, spec.Values
			}
			assert(len(spec.Names) == len(values))

			for i := 0; i < len(spec.Names); i++ {
				obj := pass.TypesInfo.Defs[spec.Names[i]]
				resultValues[obj.(*types.Const)] = values[i]

				c, ok := permittedEnumeratedConstant(obj)
				if !ok {
					continue
				}
				resultConsts = append(resultConsts, c)
			}
		}
	}

	return resultValues, resultConsts
}

func permittedEnumeratedType(t types.Type) (*types.Named, bool) {
	n, ok := t.(*types.Named)
	if !ok {
		return nil, false
	}

	if n.TypeParams() != nil {
		return nil, false
	}

	basic, ok := n.Underlying().(*types.Basic)
	if !ok {
		return nil, false
	}
	if info := basic.Info(); info&(types.IsNumeric|types.IsString) == 0 {
		return nil, false
	}
	return n, true
}

func permittedEnumeratedConstant(obj types.Object) (*types.Const, bool) {
	c, ok := obj.(*types.Const)
	if !ok {
		return nil, false
	}

	t, ok := permittedEnumeratedType(c.Type())
	if !ok {
		return nil, false
	}
	if isBlankIdentifier(obj) {
		return nil, false
	}

	if t.Obj().Parent() != c.Parent() {
		return nil, false
	}
	return c, true
}

func isBlankIdentifier(obj types.Object) bool {
	return obj.Name() == "_"
}

func genDecls(file *ast.File, opts *enumOptions) iter.Seq[*ast.GenDecl] {
	if opts.requirePkgLevel {
		return func(yield func(*ast.GenDecl) bool) {
			for _, d := range file.Decls {
				genDecl, ok := d.(*ast.GenDecl)
				if !ok {
					continue
				}
				if !yield(genDecl) {
					break
				}
			}
		}
	}
	return func(yield func(*ast.GenDecl) bool) {
		for n := range ast.Preorder(file) {
			genDecl, ok := n.(*ast.GenDecl)
			if !ok {
				continue
			}
			if !yield(genDecl) {
				break
			}
		}
	}
}

var universeIota = types.Universe.Lookup("iota")

func constantExpressionUsesIota(pass *analysis.Pass, expr ast.Expr, exprs map[*types.Const]ast.Expr) bool {
	checkIdentifier := func(obj types.Object) bool {
		if obj.Pkg() == pass.Pkg {
			c, ok := obj.(*types.Const)
			if !ok {
				return false
			}
			return constantExpressionUsesIota(pass, exprs[c], exprs)
		}
		f := new(constantValueFact)
		return pass.ImportObjectFact(obj, f) && f.Iota
	}

	for n := range ast.Preorder(expr) {
		switch n := n.(type) {
		case *ast.Ident:
			if obj := pass.TypesInfo.Uses[n]; obj != nil {
				if obj == universeIota {
					return true
				}
				if checkIdentifier(obj) {
					return true
				}
			}
		}
	}
	return false
}

func constantExpressionUsesBitwise(pass *analysis.Pass, expr ast.Expr, exprs map[*types.Const]ast.Expr) bool {
	checkIdentifier := func(obj types.Object) bool {
		if obj.Pkg() == pass.Pkg {
			c, ok := obj.(*types.Const)
			if !ok {
				return false
			}
			return constantExpressionUsesBitwise(pass, exprs[c], exprs)
		}
		f := new(constantValueFact)
		return pass.ImportObjectFact(obj, f) && f.Bitwise
	}

	for n := range ast.Preorder(expr) {
		switch n := n.(type) {
		case *ast.BinaryExpr:
			if _, ok := bitwiseOps[n.Op]; ok {
				return true
			}
		case *ast.UnaryExpr:
			if _, ok := bitwiseOps[n.Op]; ok {
				return true
			}
		case *ast.Ident:
			if obj := pass.TypesInfo.Uses[n]; obj != nil {
				if checkIdentifier(obj) {
					return true
				}
			}
		}
	}
	return false
}

func assert(x bool) {
	if !x {
		panic("assertion failed")
	}
}

var _ analysis.Fact = (*isEnumeratedFact)(nil)
var _ analysis.Fact = (*constantValueFact)(nil)

type isEnumeratedFact struct {
	Version int
	Kind    string
	File    string
	Order   int
}

func (*isEnumeratedFact) AFact()           {}
func (f *isEnumeratedFact) String() string { return "enumerated" }

type constantValueFact struct {
	Version int
	Bitwise bool
	Iota    bool
}

func (*constantValueFact) AFact() {}
func (f *constantValueFact) String() string {
	buf := []byte("constantvalue:--")
	if f.Bitwise {
		buf[len(buf)-2] = 'b'
	}
	if f.Iota {
		buf[len(buf)-1] = 'i'
	}
	return string(buf)
}
