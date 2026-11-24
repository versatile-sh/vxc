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
	"slices"
	"strings"
	"testing"
)

func TestLayoutOfTargetLinesEqualsTheWholeFileLayout(t *testing.T) {
	root := filepath.Join(build.Default.GOROOT, "src")
	if _, err := os.Stat(root); err != nil {
		t.Fatal("no GOROOT sources")
	}
	r := rand.New(rand.NewPCG(3, 4))
	files, lines := 0, 0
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
			wantCode, wantStarts := layoutAll(fset, f)
			total := fset.File(f.Package).LineCount()
			for range 4 {
				var targets []int
				for range 1 + r.IntN(8) {
					targets = append(targets, 1+r.IntN(total+1))
				}
				gotCode, gotStarts := layout(fset, f, slices.Clone(targets))
				for _, line := range targets {
					if gotCode[line] != wantCode[line] || !slices.Equal(gotStarts[line], wantStarts[line]) {
						t.Fatalf("%s line %d: code %v starts %v, whole-file code %v starts %v", p, line, gotCode[line], gotStarts[line], wantCode[line], wantStarts[line])
					}
					lines++
				}
			}
			files++
			return nil
		})
	}
	if files == 0 {
		t.Fatal("no file compared")
	}
	t.Logf("files=%d lines=%d", files, lines)
}

func TestLayoutWithoutATokenFileFallsBack(t *testing.T) {
	f := &ast.File{Name: ast.NewIdent("p")}
	gotCode, gotStarts := layout(token.NewFileSet(), f, []int{1})
	wantCode, wantStarts := layoutAll(token.NewFileSet(), f)
	if !maps.Equal(gotCode, wantCode) || len(gotStarts) != len(wantStarts) {
		t.Fatalf("code %v starts %v, whole-file code %v starts %v", gotCode, gotStarts, wantCode, wantStarts)
	}
}
