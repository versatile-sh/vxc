package nolint

import (
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEndsOfWantedStartsEqualTheWholeFileWalk(t *testing.T) {
	root := filepath.Join(build.Default.GOROOT, "src")
	if _, err := os.Stat(root); err != nil {
		t.Fatal("no GOROOT sources")
	}
	r := rand.New(rand.NewPCG(3, 4))
	files, hits := 0, 0
	for _, sub := range []string{"go", "net/http", "strings", "text", "encoding/json", "runtime/pprof", "sort"} {
		_ = filepath.WalkDir(filepath.Join(root, sub), func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				t.Fatal(err)
			}
			if d.IsDir() || !strings.HasSuffix(p, ".go") || strings.Contains(p, "testdata") {
				return nil
			}
			src, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, p, src, parser.ParseComments|parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			var begins []start
			ast.Inspect(f, func(n ast.Node) bool {
				if n != nil {
					pos := fset.PositionFor(n.Pos(), false)
					begins = append(begins, start{pos.Line, pos.Column})
				}
				return true
			})
			total := fset.File(f.Package).LineCount()
			for range 4 {
				var want []start
				for range 1 + r.IntN(8) {
					want = append(want, begins[r.IntN(len(begins))], start{1 + r.IntN(total+1), 1 + r.IntN(12)})
				}
				got, whole := ends(fset, f, want), endsAll(fset, f, want)
				if !maps.Equal(got, whole) {
					t.Fatalf("%s starts %v: ends %v, whole-file walk %v", p, want, got, whole)
				}
				hits += len(got)
			}
			for range 4 {
				want := []start{begins[r.IntN(len(begins))]}
				if got, whole := ends(fset, f, want), endsAll(fset, f, want); !maps.Equal(got, whole) {
					t.Fatalf("%s single start %v: ends %v, whole-file walk %v", p, want, got, whole)
				}
			}
			files++
			return nil
		})
	}
	if files == 0 || hits == 0 {
		t.Fatalf("files=%d hits=%d: nothing compared", files, hits)
	}
	t.Logf("files=%d hits=%d", files, hits)
}

func TestEndsWithoutATokenFileFallsBack(t *testing.T) {
	f := &ast.File{Name: ast.NewIdent("p")}
	want := []start{{1, 1}}
	got, whole := ends(token.NewFileSet(), f, want), endsAll(token.NewFileSet(), f, want)
	if !maps.Equal(got, whole) {
		t.Fatalf("ends %v, whole-file walk %v", got, whole)
	}
}
