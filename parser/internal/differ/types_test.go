//go:build parity

package differ

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/build"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	vx "github.com/versatile-sh/vxc/parser/ast"
	"github.com/versatile-sh/vxc/parser/semantic"
	"github.com/versatile-sh/vxc/parser/syntax"
)

type listed struct {
	ImportPath string
	Dir        string
	GoFiles    []string
	Export     string
	DepOnly    bool
	ImportMap  map[string]string
}

func goList(t *testing.T, dir string, patterns ...string) []listed {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "go", append([]string{"list", "-e", "-export", "-deps", "-json"}, patterns...)...)
	cmd.Dir = dir
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		t.Fatalf("go list in %s: %v", dir, err)
	}
	var pkgs []listed
	dec := json.NewDecoder(&out)
	for {
		var p listed
		if err := dec.Decode(&p); err == io.EOF {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		pkgs = append(pkgs, p)
	}
	return pkgs
}

type mapped struct {
	imp types.Importer
	m   map[string]string
}

func (i mapped) Import(path string) (*types.Package, error) {
	if to, ok := i.m[path]; ok {
		path = to
	}
	return i.imp.Import(path)
}

func TestUsesAndDefsAgainstGoTypes(t *testing.T) {
	roots := map[string][2]string{"std": {filepath.Join(build.Default.GOROOT, "src"), "std"}}
	if dir := os.Getenv("VX_PARSER_CORPUS"); dir != "" {
		pattern := "./..."
		if p := os.Getenv("VX_PARSER_TYPES_PATTERN"); p != "" {
			pattern = p
		}
		for _, name := range []string{"cobra", "etcd", "prometheus", "hugo", "kubernetes"} {
			roots[name] = [2]string{filepath.Join(dir, name), pattern}
		}
	}
	names := make([]string, 0, len(roots))
	for n := range roots {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			pkgs := goList(t, roots[name][0], roots[name][1])
			exports := map[string]string{}
			for _, p := range pkgs {
				exports[p.ImportPath] = p.Export
			}
			fset := token.NewFileSet()
			gc := importer.ForCompiler(fset, "gc", func(path string) (io.ReadCloser, error) {
				if e := exports[path]; e != "" {
					return os.Open(e)
				}
				return nil, fmt.Errorf("no export data for %s", path)
			})
			counts := map[string]int{}
			var shown int
			for _, p := range pkgs {
				if p.DepOnly || len(p.GoFiles) == 0 {
					continue
				}
				comparePackage(t, fset, mapped{gc, p.ImportMap}, p, counts, &shown)
			}
			keys := make([]string, 0, len(counts))
			for k := range counts {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				t.Logf("%s: %s: %d", name, k, counts[k])
			}
		})
	}
}

func comparePackage(t *testing.T, fset *token.FileSet, imp types.Importer, p listed, counts map[string]int, shown *int) {
	t.Helper()
	var files []*ast.File
	var srcs [][]byte
	for _, name := range p.GoFiles {
		path := filepath.Join(p.Dir, name)
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		f, err := parser.ParseFile(fset, path, src, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			counts["file go/parser rejects"]++
			continue
		}
		files = append(files, f)
		srcs = append(srcs, src)
	}
	info := &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}}
	var typeErrs []error
	conf := types.Config{Importer: imp, Error: func(err error) { typeErrs = append(typeErrs, err) }}
	pkg, _ := conf.Check(p.ImportPath, fset, files, info)
	for _, err := range typeErrs {
		if strings.Contains(err.Error(), "could not import") {
			counts["file skipped: go/types could not import a dependency of its package"] += len(files)
			return
		}
	}
	for i, f := range files {
		base := fset.File(f.Package).Base()
		objs := map[int]types.Object{}
		defs := map[int]bool{}
		for id, o := range info.Defs {
			if fset.File(id.Pos()) == fset.File(f.Package) {
				objs[int(id.Pos())-base] = o
				defs[int(id.Pos())-base] = true
			}
		}
		for id, o := range info.Uses {
			if fset.File(id.Pos()) == fset.File(f.Package) {
				objs[int(id.Pos())-base] = o
			}
		}
		firstErr := ""
		if len(typeErrs) > 0 {
			firstErr = typeErrs[0].Error()
		}
		compareFile(t, srcs[i], fset.File(f.Package).Name(), base, pkg, objs, defs, counts, shown, firstErr)
	}
}

func compareFile(t *testing.T, src []byte, path string, base int, pkg *types.Package, objs map[int]types.Object, defs map[int]bool, counts map[string]int, shown *int, typeErr string) {
	t.Helper()
	p := syntax.Parser{Bodies: syntax.All}
	f, err := p.Parse(src)
	if err != nil {
		counts["file vxc rejects"]++
		return
	}
	var r semantic.Resolver
	var info semantic.Info
	r.Resolve(f, &info)
	unresolved := map[vx.NodeID]bool{}
	for _, id := range info.Unresolved {
		unresolved[id] = true
	}
	f.Each(vx.KindIdent, func(id vx.NodeID) {
		off := int(f.IdentOffset(id))
		o, known := objs[off]
		sym, resolved := info.Of(id)
		class := classify(f, &info, id, o, known, sym, resolved, unresolved[id], defs[off], pkg, base)
		counts[class]++
		if class[0] == '!' && *shown < 40 {
			*shown++
			t.Errorf("%s:%d %s: %s (go/types %v; first type error: %s)", path, off, f.Name(f.Ident(id).NameID()), class, o, typeErr)
		}
	})
}

func classify(f *vx.File, info *semantic.Info, id vx.NodeID, o types.Object, known bool, sym int32, resolved, unresolved, def bool, pkg *types.Package, base int) string {
	parent := f.Parent[id]
	isSel := f.Kind[parent] == vx.KindSelectorExpr && f.SelectorExpr(parent).Sel() == id
	switch {
	case resolved && o != nil:
		if int(o.Pos())-base == int(f.IdentOffset(info.Ident[sym])) {
			return "same object"
		}
		if f.Kind[parent] == vx.KindKeyValueExpr {
			return "composite literal key: a field to go/types, a variable in scope to the resolver"
		}
		return "! different object"
	case resolved && def && o == nil:
		return "type switch guard: go/types declares one object per clause and none for the guard"
	case resolved:
		return "! vxc resolves, go/types has no object"
	case unresolved && o == nil:
		return "unresolved, go/types has no object (type error)"
	case unresolved && o.Parent() == types.Universe:
		return "unresolved: universe"
	case unresolved:
		if _, ok := o.(*types.PkgName); ok {
			return "unresolved: imported package name"
		}
		if o.Pkg() == pkg && o.Parent() == pkg.Scope() {
			return "unresolved: declared in another file of the package"
		}
		if o.Pkg() != pkg && dotImports(f) {
			return "unresolved: dot-imported name"
		}
		return "! unresolved, go/types resolves"
	case !known || o == nil:
		if string(f.Name(f.Ident(id).NameID())) == "_" {
			return "blank"
		}
		if f.Kind[parent] == vx.KindRoot {
			return "package clause name"
		}
		return "no object on either side"
	case isSel:
		return "selector: field, method or qualified name, needs types"
	case f.Kind[parent] == vx.KindKeyValueExpr:
		return "composite literal key: field, needs types"
	case f.Kind[parent] == vx.KindImportSpec:
		return "import name: go/types declares a package name"
	case f.Kind[parent] == vx.KindFuncDecl && f.FuncDecl(parent).Recv() != 0:
		return "method declaration: not declared by the resolver"
	case f.Kind[parent] == vx.KindFuncDecl:
		return "init function: never declared"
	}
	if tp, ok := o.(*types.TypeName); ok && tp.Pkg() == pkg {
		if _, isParam := tp.Type().(*types.TypeParam); isParam {
			return "receiver type parameter: the resolver gives it no object"
		}
	}
	return "! vxc has no object, go/types has one under " + f.Kind[parent].String()
}

func dotImports(f *vx.File) bool {
	for _, id := range f.Imports {
		if n := f.ImportSpec(id).Name(); n != 0 && string(f.Name(f.Ident(n).NameID())) == "." {
			return true
		}
	}
	return false
}
