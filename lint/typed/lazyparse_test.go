package typed

import (
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func keptTrees(t *testing.T, dir string, files []string, want map[string]bool) (ref, fast []*ast.File, refLines, fastLines [][]int, ok bool) {
	t.Helper()
	n := &node{g: &graph{ext: hosted, want: &wantSet{m: want}}, mode: modeFacts, pkg: &Package{Dir: dir, GoFiles: files, Standard: true}}
	paths := n.files()
	rset := token.NewFileSet()
	for _, p := range paths {
		f, err := parser.ParseFile(rset, p, nil, parser.AllErrors|parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			return nil, nil, nil, nil, false
		}
		ref = append(ref, f)
	}
	fset := token.NewFileSet()
	fast, ok = n.parseKept(fset, paths, make([][]byte, len(paths)))
	if !ok {
		t.Fatalf("%s: the kept-body parse failed where go/parser did not", dir)
	}
	n.stripBodies(ref)
	n.stripBodies(fast)
	for i := range ref {
		refLines = append(refLines, rset.File(ref[i].FileStart).Lines())
		fastLines = append(fastLines, fset.File(fast[i].FileStart).Lines())
	}
	return ref, fast, refLines, fastLines, true
}

func oddNames(dir string, files []string) map[string]bool {
	want := map[string]bool{"_": true}
	for _, name := range files {
		f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, name), nil, parser.SkipObjectResolution)
		if err != nil {
			continue
		}
		for _, d := range f.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok && len(fd.Name.Name)%2 == 1 {
				want[fd.Name.Name] = true
				if r := recvName(fd); r != "" {
					want[r] = true
				}
			}
		}
	}
	return want
}

func TestTheKeptBodyParseMatchesGoParserAfterStripping(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "sample.go"), []byte(scanSample), 0o644); err != nil {
		t.Fatal(err)
	}
	files := []string{"sample.go"}
	ref, fast, rl, fl, ok := keptTrees(t, dir, files, oddNames(dir, files))
	if !ok || !reflect.DeepEqual(ref, fast) || !reflect.DeepEqual(rl, fl) {
		t.Fatal("the kept-body parse differs from go/parser after stripping")
	}
}

func TestTheKeptBodyParseMatchesGoParserOnATree(t *testing.T) {
	root := os.Getenv("VXC_DEMAND_SCAN_TREE")
	if root == "" {
		root = filepath.Join(build.Default.GOROOT, "src", "go")
	}
	byDir := map[string][]string{}
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".go") {
			byDir[filepath.Dir(p)] = append(byDir[filepath.Dir(p)], filepath.Base(p))
		}
		return nil
	})
	dirs := 0
	for dir, files := range byDir {
		slices.Sort(files)
		ref, fast, rl, fl, ok := keptTrees(t, dir, files, oddNames(dir, files))
		if !ok {
			continue
		}
		if !reflect.DeepEqual(ref, fast) || !reflect.DeepEqual(rl, fl) {
			t.Errorf("%s: the kept-body parse differs from go/parser after stripping", dir)
		}
		dirs++
	}
	t.Logf("compared %d directories", dirs)
}
