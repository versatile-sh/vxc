package typed

import (
	"go/ast"
	goimporter "go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

const factlessSrc = `package p

import "unsafe"

type S struct{ a int; b struct{ c string } }
type P struct{ p *int }
type T struct{}

func NoResults(x int)                    {}
func Pure(x int, s S) int                { return x }
func NotPure(p P) int                    { return 0 }
func Ptr() *int                          { return nil }
func Err() error                         { return nil }
func Unsafe() unsafe.Pointer             { return nil }
func Even(kv []string)                   {}
func Variadic(kv ...string)              {}
func Iface(x any)                        {}
func Gen[T any](x T)                     {}
func (T) Method(p P) (int, bool)         { return 0, false }
func (T) PureMethod(x int) int           { return x }
func Arr(a [2]*int) int                  { return 0 }
`

func TestOnlyFunctionsNoIRFactCanDescribeSkipTheirIR(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "p.go", factlessSrc, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Defs: map[*ast.Ident]types.Object{}}
	if _, err := (&types.Config{Importer: goimporter.Default()}).Check("p", fset, []*ast.File{f}, info); err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{
		"NoResults": true, "Pure": false, "NotPure": true, "Ptr": false, "Err": false, "Unsafe": false,
		"Even": false, "Variadic": false, "Iface": false, "Gen": false, "Method": true, "PureMethod": false, "Arr": true,
	}
	for _, d := range f.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok {
			continue
		}
		fn := info.Defs[fd.Name].(*types.Func)
		if got := factless(fn); got != want[fd.Name.Name] {
			t.Errorf("factless(%s) = %v, want %v", fd.Name.Name, got, want[fd.Name.Name])
		}
	}
}
