package debug

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const debugImport = "github.com/versatile-sh/vxc/kit/debug"

var freeCalls = []string{"Enabled", "Begin", "NewCounter", "NewSpan"}

var freeFuncs = []string{"len", "cap", "int", "int64", "uint64", "float64", "uint32", "int32", "bool", "string"}

func TestDebugCallsCostNothingOff(t *testing.T) {
	root := filepath.Join("..", "..")
	var found []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p != root && (strings.HasPrefix(d.Name(), ".") || d.Name() == "testdata" || d.Name() == "vendor" || d.Name() == "node_modules") {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(p, ".go") && !strings.HasSuffix(p, "_test.go") {
			found = append(found, offCostFindings(t, p)...)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range found {
		t.Error(f)
	}
}

func TestOffCostCheckCatchesAnArgumentBuiltWhileOff(t *testing.T) {
	bad := offCostFindings(t, filepath.Join("testdata", "offcost", "bad.go"))
	if len(bad) != 6 {
		t.Errorf("bad.go: %d findings, want 6:\n%s", len(bad), strings.Join(bad, "\n"))
	}
	if good := offCostFindings(t, filepath.Join("testdata", "offcost", "good.go")); len(good) != 0 {
		t.Errorf("good.go: unexpected findings:\n%s", strings.Join(good, "\n"))
	}
}

func offCostFindings(t *testing.T, path string) []string {
	t.Helper()
	fset := token.NewFileSet()
	src, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(src), debugImport) {
		return nil
	}
	f, err := parser.ParseFile(fset, path, src, 0)
	if err != nil {
		t.Fatal(err)
	}
	alias := ""
	for _, im := range f.Imports {
		if v, _ := strconv.Unquote(im.Path.Value); v == debugImport {
			alias = "debug"
			if im.Name != nil {
				alias = im.Name.Name
			}
		}
	}
	if alias == "" || alias == "_" {
		return nil
	}
	recorders := map[string]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		if vs, ok := n.(*ast.ValueSpec); ok {
			for i, v := range vs.Values {
				if c, ok := v.(*ast.CallExpr); ok && i < len(vs.Names) && isDebugCall(c, alias, "NewCounter", "NewSpan") {
					recorders[vs.Names[i].Name] = true
				}
			}
		}
		return true
	})
	var out []string
	var walk func(n ast.Node, guarded bool)
	walk = func(n ast.Node, guarded bool) {
		ast.Inspect(n, func(m ast.Node) bool {
			switch x := m.(type) {
			case *ast.BlockStmt:
				g := guarded
				for _, st := range x.List {
					walk(st, g)
					if earlyReturnWhenOff(st, alias) {
						g = true
					}
				}
				return false
			case *ast.IfStmt:
				if x.Init != nil {
					walk(x.Init, guarded)
				}
				walk(x.Cond, guarded)
				walk(x.Body, guarded || isDebugCall(x.Cond, alias, "Enabled"))
				if x.Else != nil {
					walk(x.Else, guarded)
				}
				return false
			case *ast.CallExpr:
				if !guarded && recordsWhileOff(x, alias, recorders) {
					for _, a := range x.Args {
						if allocates(a) {
							out = append(out, fmt.Sprintf("%s: an argument of a debug call is built even while VXC_DEBUG is off; guard it with %s.Enabled()", fset.Position(a.Pos()), alias))
						}
					}
				}
			}
			return true
		})
	}
	walk(f, false)
	return out
}

func earlyReturnWhenOff(st ast.Stmt, alias string) bool {
	is, ok := st.(*ast.IfStmt)
	if !ok || is.Init != nil || is.Else != nil || len(is.Body.List) != 1 {
		return false
	}
	not, ok := is.Cond.(*ast.UnaryExpr)
	if _, ret := is.Body.List[0].(*ast.ReturnStmt); !ret || !ok || not.Op != token.NOT {
		return false
	}
	return isDebugCall(not.X, alias, "Enabled")
}

func recordsWhileOff(c *ast.CallExpr, alias string, recorders map[string]bool) bool {
	sel, ok := c.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	if !ok {
		return false
	}
	return (id.Name == alias && !slices.Contains(freeCalls, sel.Sel.Name)) || recorders[id.Name]
}

func isDebugCall(n ast.Node, alias string, names ...string) bool {
	c, ok := n.(*ast.CallExpr)
	if !ok {
		return false
	}
	sel, ok := c.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == alias && slices.Contains(names, sel.Sel.Name)
}

func allocates(e ast.Expr) bool {
	switch x := e.(type) {
	case *ast.BasicLit, *ast.Ident, *ast.SelectorExpr:
		return false
	case *ast.ParenExpr:
		return allocates(x.X)
	case *ast.CompositeLit, *ast.FuncLit:
		return true
	case *ast.UnaryExpr:
		return allocates(x.X)
	case *ast.BinaryExpr:
		if x.Op == token.ADD && (isString(x.X) || isString(x.Y)) {
			return true
		}
		return allocates(x.X) || allocates(x.Y)
	case *ast.CallExpr:
		if id, ok := x.Fun.(*ast.Ident); ok && slices.Contains(freeFuncs, id.Name) && id.Name != "string" {
			return slices.ContainsFunc(x.Args, allocates)
		}
		sel, ok := x.Fun.(*ast.SelectorExpr)
		return !ok || len(x.Args) != 0 || (sel.Sel.Name != "Len" && sel.Sel.Name != "Cap") || allocates(sel.X)
	case *ast.IndexExpr:
		return allocates(x.X) || allocates(x.Index)
	case *ast.StarExpr:
		return allocates(x.X)
	default:
		return true
	}
}

func isString(e ast.Expr) bool {
	lit, ok := e.(*ast.BasicLit)
	return ok && lit.Kind == token.STRING
}
