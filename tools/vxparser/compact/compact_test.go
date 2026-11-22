package compact

import (
	"go/ast"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/tools/vxparser/fork"
)

func outlineMatches(t *testing.T, name string, src []byte) {
	t.Helper()
	var q fork.Parser
	fset := token.NewFileSet()
	mode := fork.ParseComments | fork.SkipBodies
	f, ok, err := q.ParseFile(fset, name, src, mode)
	if !ok || err != nil {
		return
	}
	var tr Tree
	if !tr.Build(q.Tokens()) {
		t.Errorf("%s: Build failed on a file the parser accepts", name)
		return
	}
	var decls []Node
	for _, n := range tr.Nodes {
		if n.Kind != Spec {
			decls = append(decls, n)
		}
	}
	if len(decls) != len(f.Decls) {
		t.Errorf("%s: %d declarations, go/ast has %d", name, len(decls), len(f.Decls))
		return
	}
	cset := token.NewFileSet()
	if !q.Prepare(cset, name, src, mode) {
		t.Fatalf("%s: Prepare declined", name)
	}
	for i, n := range decls {
		d, err := q.Decl(int(n.Prev))
		if err != nil {
			t.Errorf("%s: decl %d: %v", name, i, err)
			return
		}
		if !reflect.DeepEqual(d, f.Decls[i]) {
			t.Errorf("%s: decl %d converted from the outline differs from the parsed one", name, i)
			return
		}
		if fn, ok := f.Decls[i].(*ast.FuncDecl); ok && string(q.Tokens().Text(int(n.Name))) != fn.Name.Name {
			t.Errorf("%s: decl %d name %q, want %q", name, i, q.Tokens().Text(int(n.Name)), fn.Name.Name)
		}
	}
}

func TestOutlineOfEveryRepositoryFile(t *testing.T) {
	n := 0
	err := filepath.WalkDir("../../..", func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		n++
		outlineMatches(t, path, src)
		return nil
	})
	if err != nil || n < 100 {
		t.Fatalf("walked %d files: %v", n, err)
	}
}

func TestOutlineOfTheCorpora(t *testing.T) {
	root := os.Getenv("VX_PARSE_CORPUS")
	if root == "" {
		t.Skip("set VX_PARSE_CORPUS")
	}
	for _, c := range []string{"cobra", "prometheus", "kubernetes"} {
		err := filepath.WalkDir(filepath.Join(root, c), func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
				return err
			}
			src, err := os.ReadFile(path)
			if err == nil {
				outlineMatches(t, path, src)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
