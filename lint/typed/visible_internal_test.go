package typed

import (
	"go/ast"
	stdimporter "go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"slices"
	"testing"

	"golang.org/x/tools/go/packages"

	"github.com/versatile-sh/vxc/lint/typed/internal/gcshallow"
)

func TestVisibleNamesCoverTheExportData(t *testing.T) {
	cfg := &packages.Config{Mode: packages.NeedName | packages.NeedTypes | packages.NeedSyntax | packages.NeedTypesInfo | packages.NeedImports | packages.NeedDeps}
	pkgs, err := packages.Load(cfg, "net/http", "go/types", "reflect", "encoding/json", "slices", "iter", "sync/atomic", "golang.org/x/tools/go/packages")
	if err != nil {
		t.Fatal(err)
	}
	if packages.PrintErrors(pkgs) > 0 {
		t.Fatal("a package of the corpus does not load")
	}
	checked, hidden := 0, 0
	packages.Visit(pkgs, nil, func(p *packages.Package) {
		if p.PkgPath == "unsafe" || p.Types == nil || len(p.Errors) > 0 {
			return
		}
		data, err := gcshallow.IExportShallow(p.Fset, p.Types, nil)
		if err != nil {
			t.Fatal(err)
		}
		known := map[string]*types.Package{}
		packages.Visit([]*packages.Package{p}, nil, func(d *packages.Package) {
			if d != p {
				known[d.PkgPath] = d.Types
			}
		})
		got, err := gcshallow.IImportShallow(token.NewFileSet(), gcshallow.GetPackagesFromMap(known), data, p.PkgPath, nil)
		if err != nil {
			t.Fatalf("%s: %v", p.PkgPath, err)
		}
		seen := visibleNames(p.Types)
		for _, name := range got.Scope().Names() {
			if !slices.Contains(seen, name) {
				t.Errorf("%s: %s is in the export data and not in the fingerprint", p.PkgPath, name)
			}
		}
		checked++
		hidden += len(p.Types.Scope().Names()) - len(seen)
	})
	if checked < 100 || hidden == 0 {
		t.Fatalf("checked %d packages, hid %d names", checked, hidden)
	}
}

func TestFingerprintIgnoresOnlyHiddenDeclarations(t *testing.T) {
	print := func(src string) string {
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, "p.go", "package p\n"+src, 0)
		if err != nil {
			t.Fatal(err)
		}
		pkg, err := (&types.Config{Importer: stdimporter.Default()}).Check("p", fset, []*ast.File{f}, nil)
		if err != nil {
			t.Fatal(err)
		}
		return fingerprint(pkg)
	}
	base := "type t struct{ n int }\nfunc F() t { return t{} }\nfunc g() int { return 1 }\n"
	for name, tc := range map[string]struct {
		src  string
		same bool
	}{
		"a new private function":       {base + "func h() {}\n", true},
		"a private signature":          {"type t struct{ n int }\nfunc F() t { return t{} }\nfunc g(int) int { return 1 }\n", true},
		"a private type F returns":     {"type t struct{ n string }\nfunc F() t { return t{} }\nfunc g() int { return 1 }\n", false},
		"a method of a reachable type": {base + "func (t) M() {}\n", false},
		"an exported function":         {base + "func H() {}\n", false},
	} {
		if got := print(tc.src) == print(base); got != tc.same {
			t.Errorf("%s: same fingerprint = %v, want %v", name, got, tc.same)
		}
	}
}
