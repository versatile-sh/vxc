package optionparity

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

// Origins of a point that golangci-lint's schema does not list.
const (
	FromStruct = "settings struct"
	FromValues = "runtime values"
)

// Sources are the golangci-lint 2.15.0 files the inventory is derived from: the schema, the Go files declaring the
// settings structs golangci-lint decodes the configuration into, and the lists of values a linter accepts at run time.
type Sources struct {
	Schema  []byte
	Structs map[string][]byte
	Values  []ValueSource
}

// ValueSource is a string slice variable of a linter's module whose items are values a list setting accepts.
type ValueSource struct {
	Linter, Path, Module, File, Var string
	Data                            []byte
}

// StructFiles are the files of golangci-lint's module holding the settings structs.
var StructFiles = []string{"pkg/config/linters_settings.go", "pkg/config/formatters_settings.go"}

// RuntimeValues are the value lists read at run time that the schema does not mirror.
var RuntimeValues = []ValueSource{
	{Linter: "promlinter", Path: "disabled-linters[]", Module: "github.com/yeya24/promlinter@v0.3.0", File: "promlinter.go", Var: "LintFuncNames"},
}

type structIndex struct {
	types map[string]ast.Expr
	roots map[string]ast.Expr
}

func parseStructs(files map[string][]byte) (structIndex, error) {
	idx := structIndex{types: map[string]ast.Expr{}, roots: map[string]ast.Expr{}}
	fset := token.NewFileSet()
	for _, name := range sortedNames(files) {
		f, err := parser.ParseFile(fset, name, files[name], parser.SkipObjectResolution)
		if err != nil {
			return idx, err
		}
		for _, d := range f.Decls {
			g, ok := d.(*ast.GenDecl)
			if !ok || g.Tok != token.TYPE {
				continue
			}
			for _, s := range g.Specs {
				ts := s.(*ast.TypeSpec)
				idx.types[ts.Name.Name] = ts.Type
			}
		}
	}
	for _, root := range []string{"LintersSettings", "FormatterSettings"} {
		st, ok := idx.types[root].(*ast.StructType)
		if !ok {
			return idx, fmt.Errorf("settings structs: no struct %s", root)
		}
		for _, f := range st.Fields.List {
			name, _ := tagName(f)
			if name == "" || name == "-" {
				continue
			}
			idx.roots[name] = f.Type
		}
	}
	return idx, nil
}

func sortedNames(m map[string][]byte) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

func tagName(f *ast.Field) (name string, squash bool) {
	if f.Tag == nil {
		return "", false
	}
	raw, err := strconv.Unquote(f.Tag.Value)
	if err != nil {
		return "", false
	}
	tag := reflect.StructTag(raw).Get("mapstructure")
	name, opts, _ := strings.Cut(tag, ",")
	return name, opts == "squash"
}

type structPoint struct {
	path, typ string
}

func (idx structIndex) points(linter string) []structPoint {
	root, ok := idx.roots[linter]
	if !ok {
		return nil
	}
	var out []structPoint
	idx.walk(root, "", map[string]bool{}, &out)
	return out
}

func (idx structIndex) walk(e ast.Expr, path string, seen map[string]bool, out *[]structPoint) {
	switch t := e.(type) {
	case *ast.StarExpr:
		idx.walk(t.X, path, seen, out)
	case *ast.Ident:
		if def, ok := idx.types[t.Name]; ok {
			if seen[t.Name] {
				return
			}
			seen[t.Name] = true
			defer delete(seen, t.Name)
			idx.walk(def, path, seen, out)
			return
		}
		*out = append(*out, structPoint{path: path, typ: goType(t.Name)})
	case *ast.StructType:
		for _, f := range t.Fields.List {
			name, squash := tagName(f)
			switch {
			case squash:
				idx.walk(f.Type, path, seen, out)
			case name == "" || name == "-":
			default:
				idx.walk(f.Type, join(path, name), seen, out)
			}
		}
	case *ast.ArrayType:
		idx.walk(t.Elt, path+"[]", seen, out)
	case *ast.MapType:
		if v, ok := t.Value.(*ast.InterfaceType); ok && v != nil {
			*out = append(*out, structPoint{path: path, typ: "object"})
			return
		}
		idx.walk(t.Value, join(path, "*"), seen, out)
	default:
		*out = append(*out, structPoint{path: path, typ: "any"})
	}
}

func goType(name string) string {
	switch name {
	case "string":
		return "string"
	case "bool":
		return "boolean"
	case "int", "int64", "uint", "uint64", "int32":
		return "integer"
	case "float64", "float32":
		return "number"
	}
	return "any"
}

func covers(schemaPath, structPath string) bool {
	if schemaPath == structPath || nested(schemaPath, structPath) || nested(structPath, schemaPath) {
		return true
	}
	a, b := strings.Split(schemaPath, "."), strings.Split(structPath, ".")
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] && a[i] != "*" && b[i] != "*" {
			return false
		}
	}
	return true
}

func nested(parent, child string) bool {
	return parent != "" && (strings.HasPrefix(child, parent+".") || strings.HasPrefix(child, parent+"[]"))
}

func (idx structIndex) missing(linter string, schema []Point) []Point {
	var out []Point
	for _, sp := range idx.points(linter) {
		if sp.path == "" || slices.ContainsFunc(schema, func(p Point) bool { return covers(p.Path, sp.path) }) {
			continue
		}
		if slices.ContainsFunc(out, func(p Point) bool { return p.ID == sp.path }) {
			continue
		}
		out = append(out, Point{ID: sp.path, Path: sp.path, Type: sp.typ, Origin: FromStruct})
	}
	return out
}

func stringSlice(src []byte, name string) ([]string, error) {
	f, err := parser.ParseFile(token.NewFileSet(), "", src, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	var out []string
	found := false
	take := func(id *ast.Ident, v ast.Expr) {
		lit, ok := v.(*ast.CompositeLit)
		if found || id.Name != name || !ok {
			return
		}
		found = true
		for _, e := range lit.Elts {
			if b, ok := e.(*ast.BasicLit); ok && b.Kind == token.STRING {
				s, _ := strconv.Unquote(b.Value)
				out = append(out, s)
			}
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.ValueSpec:
			for i, id := range n.Names {
				if i < len(n.Values) {
					take(id, n.Values[i])
				}
			}
		case *ast.AssignStmt:
			for i, l := range n.Lhs {
				if id, ok := l.(*ast.Ident); ok && i < len(n.Rhs) {
					take(id, n.Rhs[i])
				}
			}
		}
		return !found
	})
	if !found {
		return nil, fmt.Errorf("no string slice %s", name)
	}
	return out, nil
}

func runtimeValues(linter string, sources []ValueSource, schema []Point) ([]Point, error) {
	var out []Point
	for _, vs := range sources {
		if vs.Linter != linter {
			continue
		}
		values, err := stringSlice(vs.Data, vs.Var)
		if err != nil {
			return nil, fmt.Errorf("%s/%s: %w", vs.Module, vs.File, err)
		}
		for _, v := range values {
			id := vs.Path + "=" + v
			if slices.ContainsFunc(schema, func(p Point) bool { return p.ID == id }) {
				continue
			}
			val := v
			out = append(out, Point{ID: id, Path: vs.Path, Type: "enum", Value: &val, Origin: FromValues})
		}
	}
	return out, nil
}
