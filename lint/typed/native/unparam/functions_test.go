package unparam

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"

	"golang.org/x/tools/go/ssa"
	"golang.org/x/tools/go/ssa/ssautil"
	"golang.org/x/tools/go/types/typeutil"
)

const source = `package p

import (
	"bytes"
	"fmt"
	"os"
	"sync/atomic"
)

type live struct{ b *bytes.Buffer }

func (live) m() {}

type dead struct{}

func (dead) m() {}

type viaAtomic struct{}

type sig struct{}

func (sig) get() (viaAtomic, error) { return viaAtomic{}, nil }

func f() {
	fmt.Println(live{}, &atomic.Pointer[viaAtomic]{}, sig{}, bytes.NewBuffer(nil))
	os.Exit(1)
	fmt.Println(dead{})
}
`

func program(t *testing.T) (*ssa.Program, *types.Package) {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "p.go", source, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	ssapkg, _, err := ssautil.BuildPackage(&types.Config{Importer: importer.Default()}, fset, types.NewPackage("p", "p"), []*ast.File{f}, 0)
	if err != nil {
		t.Fatal(err)
	}
	return ssapkg.Prog, ssapkg.Pkg
}

func TestTheRecordedConversionsAreRead(t *testing.T) {
	prog, _ := program(t)
	roots, ok := makeInterfaceTypes(prog)
	if !ok || len(roots) == 0 {
		t.Fatalf("the types ssa recorded for RuntimeTypes could not be read (%d, %v): go/ssa changed, so unparam falls back to the slow RuntimeTypes", len(roots), ok)
	}
}

func TestRuntimeTypesAreTheOnesOfUpstreamThatMentionThePackage(t *testing.T) {
	prog, own := program(t)
	c := &checker{prog: prog, pkg: pkg{types: own}}
	m := mentions{pkg: own, memo: map[types.Type]bool{}}
	var want typeutil.Map
	for _, rt := range prog.RuntimeTypes() {
		if m.of(rt) {
			want.Set(rt, true)
		}
	}
	got := c.runtimeTypes()
	var have typeutil.Map
	for _, rt := range got {
		have.Set(rt, true)
		if want.At(rt) == nil {
			t.Errorf("%s is no runtime type of upstream that mentions the package", rt)
		}
	}
	want.Iterate(func(rt types.Type, _ any) {
		if have.At(rt) == nil {
			t.Errorf("the runtime type %s of upstream is missing", rt)
		}
	})
	if len(got) < 6 {
		t.Errorf("only %d runtime types: %v", len(got), got)
	}
}
