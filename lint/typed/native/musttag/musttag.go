// Package musttag is vxc's own implementation of the musttag linter with golangci-lint 2.15.0's settings: an exported
// field of a struct handed to an encoding function must carry the struct tag of that function's format.
package musttag

import (
	"fmt"
	"go/ast"
	"go/types"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

// Analyzer is musttag with the built-in functions only.
var Analyzer = New(typedapi.MusttagSettings{})

// New returns the analyzer for the built-in functions and the functions of s; an entry replaces a built-in of the same name.
func New(s typedapi.MusttagSettings) *analysis.Analyzer {
	table := builtinRules()
	for _, f := range s.Functions {
		table[f.Name] = rule{tag: f.Tag, argPos: f.ArgPos}
	}
	return &analysis.Analyzer{
		Name:     "musttag",
		Doc:      "enforce field tags in (un)marshaled structs",
		Requires: []*analysis.Analyzer{inspect.Analyzer},
		Run: func(pass *analysis.Pass) (any, error) {
			if pass.Module == nil {
				return nil, nil
			}
			return nil, scan(pass, table)
		},
	}
}

// Configure returns the analyzer for a linters.settings.musttag block.
func Configure(m map[string]any) (*analysis.Analyzer, error) {
	s, err := typedapi.DecodeMusttag(m)
	if err != nil {
		return nil, err
	}
	return New(s), nil
}

func scan(pass *analysis.Pass, table map[string]rule) error {
	var failure error
	calls := []ast.Node{(*ast.CallExpr)(nil)}
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder(calls, func(n ast.Node) {
		if failure != nil {
			return
		}
		call := n.(*ast.CallExpr)
		fn, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
		if !ok {
			return
		}
		name := trimVendor(fn.FullName())
		r, ok := table[name]
		if !ok {
			return
		}
		if r.argPos >= len(call.Args) {
			failure = fmt.Errorf("musttag: Func.ArgPos cannot be %d: %s accepts only %d argument(s)", r.argPos, name, len(call.Args))
			return
		}
		arg := call.Args[r.argPos]
		if declaredElsewhere(pass, arg) {
			return
		}
		t := pass.TypesInfo.TypeOf(arg)
		if t == nil {
			return
		}
		w := walker{module: pass.Module.Path, tag: r.tag, codecs: r.codecs, seen: map[types.Type]bool{}}
		if !w.ok(t) {
			pass.Reportf(arg.Pos(), "the given struct should be annotated with the `%s` tag", r.tag)
		}
	})
	return failure
}

type walker struct {
	module string
	tag    string
	codecs []codec
	seen   map[types.Type]bool
}

func (w *walker) ok(t types.Type) bool {
	if w.seen[t] {
		return true
	}
	w.seen[t] = true
	if w.selfEncoding(t) {
		return true
	}
	switch t := t.(type) {
	case *types.Pointer:
		return w.ok(t.Elem())
	case *types.Slice:
		return w.ok(t.Elem())
	case *types.Array:
		return w.ok(t.Elem())
	case *types.Map:
		return w.ok(t.Elem())
	case *types.Struct:
		return w.fields(t)
	case *types.Named:
		pkg := t.Obj().Pkg()
		if pkg == nil || !strings.HasPrefix(pkg.Path(), w.module) {
			return true
		}
		st, ok := t.Underlying().(*types.Struct)
		return !ok || w.fields(st)
	}
	return true
}

func (w *walker) fields(st *types.Struct) bool {
	for i := range st.NumFields() {
		f := st.Field(i)
		if !f.Exported() {
			continue
		}
		v, tagged := lookupTag(st.Tag(i), w.tag)
		if !tagged && !f.Embedded() {
			return false
		}
		if v != "-" && !w.ok(f.Type()) {
			return false
		}
	}
	return true
}

func (w *walker) selfEncoding(t types.Type) bool {
	if len(w.codecs) == 0 {
		return false
	}
	if _, ok := t.(*types.Pointer); !ok {
		t = types.NewPointer(t)
	}
	set := types.NewMethodSet(t)
	for i := range set.Len() {
		sig, ok := set.At(i).Type().(*types.Signature)
		if !ok {
			continue
		}
		for _, c := range w.codecs {
			if set.At(i).Obj().Name() == c.method && c.matches(sig) {
				return true
			}
		}
	}
	return false
}

func declaredElsewhere(pass *analysis.Pass, arg ast.Expr) bool {
	id, ok := arg.(*ast.Ident)
	if !ok {
		return false
	}
	obj := pass.TypesInfo.Uses[id]
	if obj == nil {
		return false
	}
	return pass.Fset.File(obj.Pos()) != pass.Fset.File(id.Pos())
}

func trimVendor(name string) string {
	prefix := ""
	switch {
	case strings.HasPrefix(name, "(*"):
		prefix, name = "(*", name[2:]
	case strings.HasPrefix(name, "("):
		prefix, name = "(", name[1:]
	}
	if i := strings.LastIndex(name, "/vendor/"); i >= 0 {
		return prefix + name[i+len("/vendor/"):]
	}
	return prefix + strings.TrimPrefix(name, "vendor/")
}

func lookupTag(tag, key string) (string, bool) {
	for tag != "" {
		i := 0
		for i < len(tag) && tag[i] == ' ' {
			i++
		}
		tag = tag[i:]
		if tag == "" {
			break
		}
		i = 0
		for i < len(tag) && tag[i] > ' ' && tag[i] != ':' && tag[i] != '"' && tag[i] != 0x7f {
			i++
		}
		if i == 0 || i+1 >= len(tag) || tag[i] != ':' || tag[i+1] != '"' {
			break
		}
		name := tag[:i]
		tag = tag[i+1:]
		i = 1
		for i < len(tag) && tag[i] != '"' {
			if tag[i] == '\\' {
				i++
			}
			i++
		}
		if i >= len(tag) {
			break
		}
		qvalue := tag[:i+1]
		tag = tag[i+1:]
		if key == name {
			value, err := strconv.Unquote(qvalue)
			if err != nil {
				break
			}
			return value, true
		}
	}
	return "", false
}
