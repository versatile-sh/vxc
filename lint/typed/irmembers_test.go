package typed_test

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/versatile-sh/vxc/tools/staticcheck/go/ir"
)

const irDep = `package dep

type T struct{}

func (T) M() int  { return 1 }
func (*T) P() int { return 2 }

type hidden struct{}

func (hidden) h() {}

type I interface{ N() }

type G[X any] struct{ x X }

func (g G[X]) Get() X { return g.x }

type A = T

func (A) Z() {}

var V = 3

const C = 4

func F() int { return 5 }

func Gen[X any](x X) X { return x }
`

const irUse = `package use

import "dep"

func Use() int {
	var t dep.T
	var g dep.G[int]
	_ = dep.Gen(1)
	return t.M() + (&t).P() + dep.V + dep.C + dep.F() + g.Get()
}
`

func checkIRSource(t *testing.T, fset *token.FileSet, path, src string, imp types.Importer) (*types.Package, *ast.File, *types.Info) {
	t.Helper()
	f, err := parser.ParseFile(fset, path+".go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}, Implicits: map[ast.Node]types.Object{}, Instances: map[*ast.Ident]types.Instance{}, Scopes: map[ast.Node]*types.Scope{}, Selections: map[*ast.SelectorExpr]*types.Selection{}, FileVersions: map[*ast.File]string{}}
	pkg, err := (&types.Config{Importer: imp}).Check(path, fset, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	return pkg, f, info
}

type irImporter map[string]*types.Package

func (m irImporter) Import(path string) (*types.Package, error) {
	if p, ok := m[path]; ok {
		return p, nil
	}
	return importer.Default().Import(path)
}

func TestIRMembersOfImportsAreCreatedOnFirstUseAsBefore(t *testing.T) {
	fset := token.NewFileSet()
	dep, _, _ := checkIRSource(t, fset, "dep", irDep, nil)
	use, file, info := checkIRSource(t, fset, "use", irUse, irImporter{"dep": dep})

	eager := ir.NewProgram(fset, ir.GlobalDebug)
	eagerDep := eager.CreatePackage(dep, nil, nil, true)
	prog := ir.NewProgram(fset, ir.GlobalDebug|ir.LazyImports)
	irdep := prog.CreatePackage(dep, nil, nil, true)
	if len(irdep.Members) != 2 || len(irdep.Functions) != 1 {
		t.Fatalf("an imported package starts with init and init$guard only, got %d members, %d functions", len(irdep.Members), len(irdep.Functions))
	}
	iruse := prog.CreatePackage(use, []*ast.File{file}, info, false)
	iruse.Build()

	scope := dep.Scope()
	named := scope.Lookup("T").Type().(*types.Named)
	m, p, z := named.Method(0), named.Method(1), named.Method(2)
	gen := scope.Lookup("G").Type().(*types.Named).Method(0)
	hidden := scope.Lookup("hidden").Type().(*types.Named).Method(0)
	iface := scope.Lookup("I").Type().Underlying().(*types.Interface).Method(0)
	fn := scope.Lookup("F").(*types.Func)

	var wg sync.WaitGroup
	got := make([][]*ir.Function, 8)
	for i := range got {
		wg.Go(func() {
			got[i] = []*ir.Function{prog.FuncValue(fn), prog.FuncValue(m), prog.FuncValue(p), prog.FuncValue(gen), prog.FuncValue(hidden), prog.FuncValue(z)}
		})
	}
	wg.Wait()
	for i := range got {
		for j := range got[i] {
			if got[i][j] == nil || got[i][j] != got[0][j] {
				t.Fatalf("lookup %d of call %d: %v, first call gave %v", j, i, got[i][j], got[0][j])
			}
		}
	}
	want := []*ir.Function{eager.FuncValue(fn), eager.FuncValue(m), eager.FuncValue(p), eager.FuncValue(gen), eager.FuncValue(hidden), eager.FuncValue(z)}
	for j, f := range got[0] {
		if f.Pkg != irdep || f.Synthetic != "from type information" || len(f.Params) != 0 {
			t.Fatalf("member %d: package %v, synthetic %q, %d params", j, f.Pkg, f.Synthetic, len(f.Params))
		}
		if w := want[j]; w == nil || w.Pkg != eagerDep || f.Name() != w.Name() || f.RelString(nil) != w.RelString(nil) || f.Signature.String() != w.Signature.String() || f.Synthetic != w.Synthetic {
			t.Fatalf("member %d: lazy %s %s, eager %v", j, f.RelString(nil), f.Signature, w)
		}
	}
	if irdep.Func("F") != got[0][0] {
		t.Fatal("Package.Func and Program.FuncValue disagree")
	}
	if prog.FuncValue(iface) != nil {
		t.Fatal("an interface method has no function")
	}
	if irdep.Func("missing") != nil || irdep.Func("init") != irdep.Functions[0] {
		t.Fatal("an unknown name has no member; init is created with the package")
	}
	if len(eagerDep.Members) <= len(irdep.Members) {
		t.Fatalf("the lazy package created %d members, the eager one %d", len(irdep.Members), len(eagerDep.Members))
	}
	if c := prog.ConstValue(scope.Lookup("C").(*types.Const)); c == nil || c != prog.ConstValue(scope.Lookup("C").(*types.Const)) {
		t.Fatal("a constant of an imported package is one value")
	}
}

func TestVendoredStaticcheckCarriesEveryPatch(t *testing.T) {
	tools := filepath.Join("..", "..", "tools")
	script, err := os.ReadFile(filepath.Join(tools, "vendor-staticcheck.sh"))
	if err != nil {
		t.Fatal(err)
	}
	patches, err := filepath.Glob(filepath.Join(tools, "staticcheck-*.patch"))
	if err != nil || len(patches) == 0 {
		t.Fatalf("no patches: %v", err)
	}
	for _, patch := range patches {
		name := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(patch), "staticcheck-"), ".patch")
		if !strings.Contains(string(script), filepath.Base(patch)) && !strings.Contains(string(script), " "+name+" ") && !strings.Contains(string(script), " "+name+";") {
			t.Errorf("%s is not applied by vendor-staticcheck.sh", filepath.Base(patch))
		}
		body, err := os.ReadFile(patch)
		if err != nil {
			t.Fatal(err)
		}
		var target string
		var src []byte
		for line := range strings.SplitSeq(string(body), "\n") {
			switch {
			case strings.HasPrefix(line, "+++ "):
				target = strings.TrimPrefix(strings.Fields(line)[1], "w/")
				target = strings.TrimPrefix(target, "i/")
				if src, err = os.ReadFile(filepath.Join(tools, "staticcheck", target)); err != nil {
					t.Fatalf("%s: %v", filepath.Base(patch), err)
				}
			case strings.HasPrefix(line, "+") && strings.TrimSpace(line[1:]) != "":
				if !strings.Contains(string(src), line[1:]) {
					t.Errorf("%s: %s lost %q", filepath.Base(patch), target, line[1:])
				}
			}
		}
	}
}
